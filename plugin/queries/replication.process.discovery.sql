-- The discovery and metric queries must derive replication_id using the same rule.
--
-- replication_id depends only on the sender's own row, so it does not change when other standbys connect or
-- disconnect. Templates that switch item prototype keys from {#APPLICATION_NAME} to {#REPLICATION_ID} keep existing
-- items and history because Zabbix server matches discovered items by the previous prototype key, which is resolved
-- with {#APPLICATION_NAME}.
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
		CONCAT('__zbx_replication_id__:client:', application_name, '@',
			COALESCE(host(client_addr), 'local')) AS replication_id,
		COALESCE(host(client_addr), '') AS client_addr,
		pid
	FROM pg_stat_replication
) T
