/*
** Copyright (C) 2001-2026 Zabbix SIA
**
** This program is free software: you can redistribute it and/or modify it under the terms of
** the GNU Affero General Public License as published by the Free Software Foundation, version 3.
**
** This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY;
** without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
** See the GNU Affero General Public License for more details.
**
** You should have received a copy of the GNU Affero General Public License along with this program.
** If not, see <https://www.gnu.org/licenses/>.
**/

package plugin

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/omeid/go-yarn"
	"golang.zabbix.com/sdk/errs"
	"golang.zabbix.com/sdk/log"
	"golang.zabbix.com/sdk/metric"
	"golang.zabbix.com/sdk/tlsconfig"
	"golang.zabbix.com/sdk/uri"
)

const (
	// pgx DSN parameter names.
	dsnHost          = "host"
	dsnPort          = "port"
	dsnDatabase      = "dbname"
	dsnUser          = "user"
	dsnPassword      = "password"
	dsnSSLMode       = "sslmode"
	dsnSSLRootCert   = "sslrootcert"
	dsnSSLCert       = "sslcert"
	dsnSSLKey        = "sslkey"
	dsnQueryExecMode = "default_query_exec_mode"

	// connType
	disable    = "disable"
	require    = "require"
	verifyCa   = "verify-ca"
	verifyFull = "verify-full"

	MinSupportedPGVersion = 100000
)

type PostgresClient interface {
	Query(ctx context.Context, query string, args ...interface{}) (rows *sql.Rows, err error)
	QueryByName(ctx context.Context, queryName string, args ...interface{}) (rows *sql.Rows, err error)
	QueryRow(ctx context.Context, query string, args ...interface{}) (row *sql.Row, err error)
	QueryRowByName(ctx context.Context, queryName string, args ...interface{}) (row *sql.Row, err error)
	PostgresVersion() int
}

// PGConn holds pointer to the Pool of PostgreSQL Instance.
type PGConn struct {
	client         *sql.DB
	callTimeout    time.Duration
	ctx            context.Context
	lastTimeAccess time.Time
	version        int
	queryStorage   *yarn.Yarn
	address        string
}

type connID struct {
	uri       uri.URI
	cacheMode string
}

type dsnOptions struct {
	host       string
	port       string
	dbname     string
	user       string
	password   string
	cacheMode  string
	tlsDetails *tlsconfig.Details
}

var errorQueryNotFound = "query %q not found"

// Query wraps pgxpool.Query.
func (conn *PGConn) Query(ctx context.Context, query string, args ...interface{}) (rows *sql.Rows, err error) {
	rows, err = conn.client.QueryContext(ctx, query, args...)

	if ctxErr := ctx.Err(); ctxErr != nil {
		err = ctxErr
	}

	return
}

// QueryByName executes a query from queryStorage by its name and returns a single row.
func (conn *PGConn) QueryByName(ctx context.Context, queryName string, args ...any) (*sql.Rows, error) {
	querySQL, ok := (*conn.queryStorage).Get(queryName + sqlExt)
	if ok {
		normalizedSQL := strings.TrimRight(strings.TrimSpace(querySQL), ";")

		return conn.Query(ctx, normalizedSQL, args...)
	}

	return nil, fmt.Errorf(errorQueryNotFound, queryName)
}

// QueryRow wraps pgxpool.QueryRow.
func (conn *PGConn) QueryRow(ctx context.Context, query string, args ...interface{}) (row *sql.Row, err error) {
	row = conn.client.QueryRowContext(ctx, query, args...)

	if ctxErr := ctx.Err(); ctxErr != nil {
		err = ctxErr
	}

	return
}

// QueryRowByName executes a query from queryStorage by its name and returns a single row.
func (conn *PGConn) QueryRowByName(
	ctx context.Context, queryName string, args ...any,
) (*sql.Row, error) {
	querySQL, ok := (*conn.queryStorage).Get(queryName + sqlExt)
	if ok {
		normalizedSQL := strings.TrimRight(strings.TrimSpace(querySQL), ";")

		return conn.QueryRow(ctx, normalizedSQL, args...)
	}

	return nil, fmt.Errorf(errorQueryNotFound, queryName)
}

// GetPostgresVersion exec SQL query to retrieve the version of PostgreSQL server we are currently connected to.
func getPostgresVersion(ctx context.Context, conn *sql.DB) (version int, err error) {
	err = conn.QueryRowContext(ctx, `select current_setting('server_version_num');`).Scan(&version)

	return
}

// PostgresVersion returns the version of PostgreSQL server we are currently connected to.
func (conn *PGConn) PostgresVersion() int {
	return conn.version
}

// updateAccessTime updates the last time a connection was accessed.
func (conn *PGConn) updateAccessTime() {
	conn.lastTimeAccess = time.Now()
}

// ConnManager is a thread-safe structure for manage connections.
type ConnManager struct {
	connectionsMu  sync.Mutex
	connections    map[connID]*PGConn
	keepAlive      time.Duration
	connectTimeout time.Duration
	callTimeout    time.Duration
	Destroy        context.CancelFunc
	queryStorage   yarn.Yarn
}

// NewConnManager initializes connManager structure and runs Go Routine that watches for unused connections.
func NewConnManager(keepAlive, connectTimeout, callTimeout,
	hkInterval time.Duration, queryStorage yarn.Yarn,
) *ConnManager {
	ctx, cancel := context.WithCancel(context.Background())

	connMgr := &ConnManager{
		connections:    make(map[connID]*PGConn),
		keepAlive:      keepAlive,
		connectTimeout: connectTimeout,
		callTimeout:    callTimeout,
		Destroy:        cancel, // Destroy stops originated goroutines and closes connections.
		queryStorage:   queryStorage,
	}

	go connMgr.housekeeper(ctx, hkInterval)

	return connMgr
}

// closeUnused closes each connection that has not been accessed at least within the keepalive interval.
func (c *ConnManager) closeUnused() {
	c.connectionsMu.Lock()
	defer c.connectionsMu.Unlock()

	for ci, conn := range c.connections {
		if time.Since(conn.lastTimeAccess) > c.keepAlive {
			conn.client.Close()
			delete(c.connections, ci)
			Impl.Debugf("[%s] Closed unused connection: %s", Name, ci.uri.Addr())
		}
	}
}

// closeAll closes all existed connections.
func (c *ConnManager) closeAll() {
	c.connectionsMu.Lock()
	for ci, conn := range c.connections {
		conn.client.Close()
		delete(c.connections, ci)
	}
	c.connectionsMu.Unlock()
}

// housekeeper repeatedly checks for unused connections and closes them.
func (c *ConnManager) housekeeper(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)

	for {
		select {
		case <-ctx.Done():
			ticker.Stop()
			c.closeAll()

			return
		case <-ticker.C:
			c.closeUnused()
		}
	}
}

// create creates a new connection with given credentials.
//
//nolint:gocritic,funcorder // we'll fix this during refactor.
func (c *ConnManager) create(ci connID, details *tlsconfig.Details) (*PGConn, error) {
	ctx := context.Background()

	host := ci.uri.Host()
	port := ci.uri.Port()

	if ci.uri.Scheme() == "unix" {
		socket := ci.uri.Addr()
		host = filepath.Dir(socket)

		ext := filepath.Ext(filepath.Base(socket))
		if len(ext) <= 1 {
			return nil, fmt.Errorf("incorrect socket: %q", socket)
		}

		port = ext[1:]
	}

	dbname, err := url.QueryUnescape(ci.uri.GetParam("dbname"))
	if err != nil {
		return nil, err
	}

	client, err := createClient(
		createDSN(&dsnOptions{
			host:       host,
			port:       port,
			dbname:     dbname,
			user:       ci.uri.User(),
			password:   ci.uri.Password(),
			cacheMode:  ci.cacheMode,
			tlsDetails: details,
		}),
		c.connectTimeout,
	)
	if err != nil {
		return nil, err
	}

	serverVersion, err := getPostgresVersion(ctx, client)
	if err != nil {
		client.Close()
		return nil, err
	}

	if serverVersion < MinSupportedPGVersion {
		client.Close()
		return nil, fmt.Errorf("PostgreSQL version %d is not supported", serverVersion)
	}

	Impl.Debugf("[%s] Created new connection: %s", Name, ci.uri.Addr())

	return &PGConn{
		client:         client,
		callTimeout:    c.callTimeout,
		version:        serverVersion,
		lastTimeAccess: time.Now(),
		ctx:            ctx,
		queryStorage:   &c.queryStorage,
		address:        ci.uri.Addr(),
	}, nil
}

func createDSN(options *dsnOptions) string {
	values := url.Values{
		dsnHost:     {options.host},
		dsnPort:     {options.port},
		dsnDatabase: {options.dbname},
		dsnUser:     {options.user},
	}

	optional := map[string]string{
		dsnPassword:      options.password,
		dsnSSLMode:       string(options.tlsDetails.TLSConnect),
		dsnSSLRootCert:   options.tlsDetails.TLSCaFile,
		dsnSSLCert:       options.tlsDetails.TLSCertFile,
		dsnSSLKey:        options.tlsDetails.TLSKeyFile,
		dsnQueryExecMode: options.cacheMode,
	}

	for key, value := range optional {
		if value != "" {
			values.Set(key, value)
		}
	}

	// pgx requires "postgresql://" to parse the DSN as a URI:
	// https://github.com/jackc/pgx/blob/v5.11.0/pgconn/config.go#L359-L366
	// "?" puts all fields in the query; PostgreSQL requires "%20" for spaces, while url.Values.Encode uses "+":
	// https://www.postgresql.org/docs/current/libpq-connect.html#LIBPQ-CONNSTRING-URIS
	return "postgresql://?" + strings.ReplaceAll(values.Encode(), "+", "%20")
}

// pgxCacheMode maps legacy and empty (non-session) CacheMode values to their pgx/v5 equivalents.
func pgxCacheMode(mode string) string {
	switch mode {
	case "", cacheModePrepareLegacy:
		return cacheModeCacheStatement
	case cacheModeDescribeLegacy:
		return cacheModeCacheDescribe
	default:
		return mode
	}
}

func renameTLS(in string) string {
	switch in {
	case "required":
		return "require"
	case "verify_ca":
		return "verify-ca"
	case "verify_full":
		return "verify-full"
	default:
		return in
	}
}

func createClient(dsn string, timeout time.Duration) (*sql.DB, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	config.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{}
		ctxTimeout, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		conn, err := d.DialContext(ctxTimeout, network, addr)

		return conn, err
	}

	return stdlib.OpenDB(*config.ConnConfig), nil
}

// GetConnection returns an existing connection or creates a new one.
func (c *ConnManager) GetConnection(
	ci connID, params map[string]string, //nolint:gocritic
) (*PGConn, error) {
	conn := c.getConn(ci)
	if conn != nil {
		return conn, nil
	}

	details, err := getTLSDetails(params)
	if err != nil {
		return nil, err
	}

	conn, err = c.create(ci, details)
	if err != nil {
		return nil, errs.Wrap(err, "failed to create connection")
	}

	return c.setConn(ci, conn), nil
}

// get returns a connection with given uri if it exists and also updates
// lastTimeAccess, otherwise returns nil.
func (c *ConnManager) getConn(cd connID) *PGConn { //nolint:gocritic
	c.connectionsMu.Lock()
	defer c.connectionsMu.Unlock()

	conn, ok := c.connections[cd]
	if !ok {
		return nil
	}

	conn.updateAccessTime()

	return conn
}

func (c *ConnManager) setConn(cd connID, conn *PGConn) *PGConn { //nolint:gocritic
	c.connectionsMu.Lock()
	defer c.connectionsMu.Unlock()

	existingConn, ok := c.connections[cd]
	if ok {
		conn.client.Close() //nolint:errcheck,gosec

		log.Debugf("Closed redundant connection: %s", cd.uri.Addr())

		return existingConn
	}

	c.connections[cd] = conn

	return conn
}

func getTLSDetails(params map[string]string) (*tlsconfig.Details, error) {
	tlsType := renameTLS(params[tlsConnectParam])
	validateCA := true

	if tlsType == "" {
		tlsType = disable
	}

	details := tlsconfig.NewDetails(
		params[metric.SessionParam],
		params[uriParam],
		tlsconfig.WithTLSCaFile(params[tlsCAParam]),
		tlsconfig.WithTLSCertFile(params[tlsCertParam]),
		tlsconfig.WithTLSKeyFile(params[tlsKeyParam]),
		tlsconfig.WithTLSConnect(tlsconfig.TLSConnectionType(tlsType)), // simple conversion due to its limited usage
		tlsconfig.WithAllowedConnections(
			disable,
			require,
			verifyCa,
			verifyFull,
		),
	)

	if tlsType == disable || tlsType == require {
		validateCA = false
	}

	err := details.Validate(validateCA, false, false)
	if err != nil {
		return nil, errs.Wrap(err, "cannot validate TLS configuration")
	}

	return &details, nil
}

func createConnID(params map[string]string) (connID, error) {
	u, err := uri.NewWithCreds(
		fmt.Sprintf("%s?dbname=%s", params[uriParam], url.QueryEscape(params[databaseParam])),
		params[userParam],
		params[passwordParam],
		uriDefaults,
	)
	if err != nil {
		return connID{}, err
	}

	return connID{uri: *u, cacheMode: pgxCacheMode(params[cacheModeParam])}, nil
}
