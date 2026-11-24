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
	"database/sql/driver"
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func Test_replicationProcessHandlers(t *testing.T) {
	t.Parallel()

	type handler func(ctx context.Context, conn PostgresClient, key string, params map[string]string,
		extraParams ...string) (any, error)

	handlers := []struct {
		name    string
		key     string
		query   string
		handler handler
	}{
		{"discovery", keyReplicationProcessNameDiscovery, replicationProcessDiscoveryQuery,
			processNameDiscoveryHandler},
		{"info", keyReplicationProcessInfo, replicationProcessInfoQuery, replicationHandler},
	}

	tests := []struct {
		name    string
		row     []driver.Value
		err     error
		want    any
		wantErr error
	}{
		{
			"+valid",
			[]driver.Value{false, `{"data":[]}`},
			nil,
			`{"data":[]}`,
			nil,
		},
		{
			"+noSenders",
			[]driver.Value{nil, `{"data":[]}`},
			nil,
			`{"data":[]}`,
			nil,
		},
		{
			"-insufficientPrivileges",
			[]driver.Value{true, `{"data":[]}`},
			nil,
			nil,
			errReplicationInsufficientPrivileges,
		},
		{
			"-queryErr",
			nil,
			errors.New("query err"),
			nil,
			errors.New("query err"),
		},
	}

	for _, h := range handlers {
		for _, tt := range tests {
			t.Run(h.name+tt.name, func(t *testing.T) {
				t.Parallel()

				db, mock, err := sqlmock.New()
				if err != nil {
					t.Fatalf("failed to create sql mock: %s", err.Error())
				}

				defer db.Close()

				rows := sqlmock.NewRows([]string{"insufficient_privileges", "result"})
				if tt.row != nil {
					rows.AddRow(tt.row...)
				}

				mock.ExpectQuery(regexp.QuoteMeta(h.query)).
					WillReturnRows(rows).
					WillReturnError(tt.err)

				got, err := h.handler(context.Background(), &PGConn{client: db}, h.key, nil)
				if (err != nil) != (tt.wantErr != nil) {
					t.Fatalf("handler() error = %v, wantErr %v", err, tt.wantErr)
				}

				if errors.Is(tt.wantErr, errReplicationInsufficientPrivileges) &&
					!errors.Is(err, errReplicationInsufficientPrivileges) {
					t.Fatalf("handler() error = %v, want %v", err, tt.wantErr)
				}

				if !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("handler() = %v, want %v", got, tt.want)
				}

				err = mock.ExpectationsWereMet()
				if err != nil {
					t.Fatalf("sql mock expectations were not met: %s", err.Error())
				}
			})
		}
	}
}
