-- The discovery and metric queries must derive replication_id using the same rule.
--
-- replication_id depends only on the sender's own row, so it does not change when other standbys connect or
-- disconnect. Templates that switch item prototype keys from {#APPLICATION_NAME} to {#REPLICATION_ID} keep existing
-- items and history because Zabbix server matches discovered items by the previous prototype key, which is resolved
-- with {#APPLICATION_NAME}.
--
-- Without pg_read_all_stats (also granted by pg_monitor), PostgreSQL hides the WAL sender columns, including state,
-- even if the sender belongs to the monitoring role. client_addr and client_port of other roles' senders are hidden as
-- well. client_port is -1 for Unix-socket connections, so NULL means the sender details are hidden.
SELECT
	bool_or(client_port IS NULL OR state IS NULL),
	json_build_object(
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
		CONCAT(application_name, '@', COALESCE(host(client_addr), 'local')) AS replication_id,
		COALESCE(host(client_addr), '') AS client_addr,
		client_port,
		state,
		pid
	FROM pg_stat_replication
) T
