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
	"errors"

	"github.com/jackc/pgx/v4"
	"golang.zabbix.com/sdk/zbxerr"
)

// processNameDiscoveryHandler gets names of all sender processes in pg_stat_replication
// and returns JSON if all is OK or nil otherwise.
func processNameDiscoveryHandler(ctx context.Context, conn PostgresClient,
	_ string, _ map[string]string, _ ...string) (any, error) {
	var result string

	// This must use the same replication ID rule as keyReplicationProcessInfo. For a unique application name,
	// keeping replication_id equal to application_name lets an updated template retain the existing item key and
	// history. A composite ID is used only when duplicate application names would otherwise identify the same item.
	query := `SELECT json_build_object(
		'data',
		COALESCE(
			json_agg(json_build_object(
				'{#APPLICATION_NAME}', application_name,
				'{#REPLICATION_ID}', replication_id,
				'{#CLIENT_ADDR}', client_addr,
				'{#PID}', pid
			)),
			'[]'
		)
	)
	FROM (
		SELECT
			application_name,
			CASE
				WHEN COUNT(*) OVER (PARTITION BY application_name) = 1 THEN application_name
				ELSE CONCAT('__zbx_replication_id__:client:', application_name, '@',
					COALESCE(host(client_addr), 'local'))
			END AS replication_id,
			COALESCE(host(client_addr), '') AS client_addr,
			pid
		FROM pg_stat_replication
	) T`

	row, err := conn.QueryRow(ctx, query)
	if err != nil {
		return nil, zbxerr.ErrorCannotFetchData.Wrap(err)
	}

	err = row.Scan(&result)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, zbxerr.ErrorEmptyResult.Wrap(err)
		}

		return nil, zbxerr.ErrorCannotFetchData.Wrap(err)
	}

	return result, nil
}
