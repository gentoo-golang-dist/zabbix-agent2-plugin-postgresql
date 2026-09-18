-- The discovery and metric queries must derive replication_id using the same rule.
--
-- Keep replication_id equal to application_name when that name is unique. Therefore, a template changed from
-- {#APPLICATION_NAME} to {#REPLICATION_ID} produces the same item key and Zabbix retains the existing item ID and
-- history. Only duplicate application names receive a composite ID because their old item identity was ambiguous.
SELECT json_build_object(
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
) T
