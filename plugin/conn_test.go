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
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.zabbix.com/sdk/tlsconfig"
)

func Test_createDSN(t *testing.T) {
	t.Parallel()

	type args struct {
		host     string
		port     string
		dbname   string
		user     string
		password string
		mode     string
		details  tlsconfig.Details
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			"default",
			args{host: "127.0.0.1", port: "123", dbname: "postgres", user: "foo"},
			[]string{"host=127.0.0.1", "port=123", "dbname=postgres", "user=foo"},
		},
		{
			"with_password",
			args{host: "127.0.0.1", port: "123", dbname: "postgres", user: "foo", password: "bar"},
			[]string{"host=127.0.0.1", "port=123", "dbname=postgres", "user=foo", "password=bar"},
		},
		{
			"tls_connect_require",
			args{
				host:    "127.0.0.1",
				port:    "123",
				dbname:  "postgres",
				user:    "foo",
				details: tlsconfig.Details{TLSConnect: "require"}},
			[]string{"host=127.0.0.1", "port=123", "dbname=postgres", "user=foo", "sslmode=require"},
		},
		{
			"tls_connect_verify_ca",
			args{
				host:    "127.0.0.1",
				port:    "123",
				dbname:  "postgres",
				user:    "foo",
				details: tlsconfig.Details{TLSConnect: "verify-ca", TLSCaFile: "path/to/ca"}},
			[]string{
				"host=127.0.0.1",
				"port=123",
				"dbname=postgres",
				"user=foo",
				"sslmode=verify-ca",
				"sslrootcert=path/to/ca",
			},
		},
		{
			"tls_full",
			args{
				host:   "127.0.0.1",
				port:   "123",
				dbname: "postgres",
				user:   "foo",
				mode:   cacheModeCacheStatement,
				details: tlsconfig.Details{
					TLSConnect:  "verify-full",
					TLSCaFile:   "path/to/ca",
					TLSCertFile: "path/to/cert",
					TLSKeyFile:  "path/to/key",
				}},
			[]string{
				"host=127.0.0.1", "port=123",
				"dbname=postgres",
				"user=foo",
				"default_query_exec_mode=cache_statement",
				"sslmode=verify-full",
				"sslrootcert=path/to/ca",
				"sslcert=path/to/cert",
				"sslkey=path/to/key",
			},
		},
		{
			"full",
			args{
				host:   "127.0.0.1",
				port:   "123",
				dbname: "postgres",
				user:   "foo",
				details: tlsconfig.Details{
					TLSConnect:  "verify-full",
					TLSCaFile:   "path/to/ca",
					TLSCertFile: "path/to/cert",
					TLSKeyFile:  "path/to/key",
				}},
			[]string{
				"host=127.0.0.1", "port=123",
				"dbname=postgres",
				"user=foo",
				"sslmode=verify-full",
				"sslrootcert=path/to/ca",
				"sslcert=path/to/cert",
				"sslkey=path/to/key",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dsn := createDSN(&dsnOptions{
				host:       tt.args.host,
				port:       tt.args.port,
				dbname:     tt.args.dbname,
				user:       tt.args.user,
				password:   tt.args.password,
				cacheMode:  tt.args.mode,
				tlsDetails: &tt.args.details,
			})

			parsed, err := url.Parse(dsn)
			if err != nil {
				t.Fatalf("createDSN() returned an invalid URL: %v", err)
			}

			if parsed.Scheme != "postgresql" {
				t.Errorf("createDSN() scheme = %q, want postgresql", parsed.Scheme)
			}

			got := queryValues(parsed.Query())
			if !sameValues(got, tt.want) {
				t.Errorf(
					"createDSN() values = %v, want %v, test checks for values and not value order",
					got,
					tt.want,
				)
			}
		})
	}
}

func Test_pgxCacheMode(t *testing.T) {
	t.Parallel()

	type args struct {
		mode string
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{
			"+valid",
			args{
				cacheModeCacheStatement,
			},
			cacheModeCacheStatement,
		},
		{
			"+empty",
			args{
				"",
			},
			cacheModeCacheStatement,
		},
		{
			"+cacheDescribe",
			args{
				cacheModeCacheDescribe,
			},
			cacheModeCacheDescribe,
		},
		{
			"+prepareLegacy",
			args{
				cacheModePrepareLegacy,
			},
			cacheModeCacheStatement,
		},
		{
			"+describeLegacy",
			args{
				cacheModeDescribeLegacy,
			},
			cacheModeCacheDescribe,
		},
		{
			"-invalid",
			args{
				invalidCacheMode,
			},
			invalidCacheMode,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := pgxCacheMode(tt.args.mode)
			if got != tt.want {
				t.Fatalf("pgxCacheMode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_createConnID(t *testing.T) {
	t.Parallel()

	type args struct {
		cacheMode       string
		legacyCacheMode string
	}

	tests := []struct {
		name string
		args args
	}{
		{
			"+valid",
			args{
				cacheModeCacheStatement,
				cacheModePrepareLegacy,
			},
		},
		{
			"+describeLegacy",
			args{
				cacheModeCacheDescribe,
				cacheModeDescribeLegacy,
			},
		},
		{
			"+emptyDefault",
			args{
				cacheModeCacheStatement,
				"",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params := map[string]string{
				uriParam:       "tcp://localhost:5432",
				userParam:      "postgres",
				passwordParam:  "",
				databaseParam:  "postgres",
				cacheModeParam: tt.args.cacheMode,
			}

			currentID, err := createConnID(params)
			if err != nil {
				t.Fatalf("createConnID() error = %v", err)
			}

			params[cacheModeParam] = tt.args.legacyCacheMode

			legacyID, err := createConnID(params)
			if err != nil {
				t.Fatalf("createConnID() error = %v", err)
			}

			if currentID != legacyID {
				t.Fatalf(
					"createConnID() returned different identifiers for equivalent cache modes %q and %q",
					tt.args.cacheMode,
					tt.args.legacyCacheMode,
				)
			}
		})
	}
}

func Test_createDSNEncodesURLValues(t *testing.T) {
	t.Parallel()

	type want struct {
		host                 string
		database             string
		user                 string
		password             string
		defaultQueryExecMode string
	}

	tests := []struct {
		name    string
		options *dsnOptions
		want    want
	}{
		{
			"+valid",
			&dsnOptions{
				host:       "database host",
				port:       "5432",
				dbname:     "database name",
				user:       "user name",
				password:   `pass word'\tail`,
				cacheMode:  cacheModeCacheStatement,
				tlsDetails: &tlsconfig.Details{},
			},
			want{
				host:                 "database host",
				database:             "database name",
				user:                 "user name",
				password:             `pass word'\tail`,
				defaultQueryExecMode: "cache statement",
			},
		},
		{
			"+literalPlusInPassword",
			&dsnOptions{
				host:       "database host",
				port:       "5432",
				dbname:     "database name",
				user:       "user name",
				password:   "pass+word",
				cacheMode:  cacheModeCacheStatement,
				tlsDetails: &tlsconfig.Details{},
			},
			want{
				host:                 "database host",
				database:             "database name",
				user:                 "user name",
				password:             "pass+word",
				defaultQueryExecMode: "cache statement",
			},
		},
		{
			"+ipv6Host",
			&dsnOptions{
				host:       "::1",
				port:       "5432",
				dbname:     "database name",
				user:       "user name",
				password:   `pass word'\tail`,
				cacheMode:  cacheModeCacheStatement,
				tlsDetails: &tlsconfig.Details{},
			},
			want{
				host:                 "::1",
				database:             "database name",
				user:                 "user name",
				password:             `pass word'\tail`,
				defaultQueryExecMode: "cache statement",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dsn := createDSN(tt.options)

			config, err := pgxpool.ParseConfig(dsn)
			if err != nil {
				t.Fatalf("createDSN() produced an invalid connection string: %v", err)
			}

			got := want{
				host:                 config.ConnConfig.Host,
				database:             config.ConnConfig.Database,
				user:                 config.ConnConfig.User,
				password:             config.ConnConfig.Password,
				defaultQueryExecMode: config.ConnConfig.DefaultQueryExecMode.String(),
			}

			diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(want{}))
			if diff != "" {
				t.Fatalf("createDSN() parsed configuration mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func Test_renameTLS(t *testing.T) {
	type args struct {
		in string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"rqeuired", args{"required"}, "require"},
		{"verify_ca", args{"verify_ca"}, "verify-ca"},
		{"verify_full", args{"verify_full"}, "verify-full"},
		{"any_other_string", args{"foobar"}, "foobar"},
		{"empty", args{""}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renameTLS(tt.args.in); got != tt.want {
				t.Errorf("renameTLS() = %v, want %v", got, tt.want)
			}
		})
	}
}

func sameValues(x, y []string) bool {
	if len(x) != len(y) {
		return false
	}

	dif := make(map[string]int)
	for _, v := range x {
		dif[v]++
	}

	for _, v := range y {
		if _, ok := dif[v]; !ok {
			return false
		}

		dif[v]--

		if dif[v] == 0 {
			delete(dif, v)
		}
	}

	return len(dif) == 0
}

func queryValues(values url.Values) []string {
	result := make([]string, 0, len(values))

	for key, entries := range values {
		for _, value := range entries {
			result = append(result, key+"="+value)
		}
	}

	return result
}
