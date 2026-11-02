-- The discovery and metric queries must derive replication_id using the same rule.
--
-- replication_id depends only on the sender's own row, so it does not change when other standbys connect or
-- disconnect.
--
-- Expose every row under both identifiers so templates released before {#REPLICATION_ID} can continue looking up
-- metrics by application_name. A legacy application_name key is omitted if it equals another sender's
-- replication_id, so a lookup by replication_id never returns another sender's metrics.
--
-- Without pg_read_all_stats (also granted by pg_monitor), PostgreSQL hides the WAL sender columns, including state
-- and lag, even if the sender belongs to the monitoring role. client_addr and client_port of other roles' senders are
-- hidden as well. client_port is -1 for Unix-socket connections, so NULL means the sender details are hidden.
WITH S AS (
	SELECT
		application_name,
		CONCAT(application_name, '@', COALESCE(host(client_addr), 'local')) AS replication_id,
		client_port,
		state,
		EXTRACT(epoch FROM COALESCE(flush_lag, '0'::interval)) AS flush_lag,
		EXTRACT(epoch FROM COALESCE(replay_lag, '0'::interval)) AS replay_lag,
		EXTRACT(epoch FROM COALESCE(write_lag, '0'::interval)) AS write_lag
	FROM pg_stat_replication
)
SELECT
	bool_or(S.client_port IS NULL OR S.state IS NULL),
	json_object_agg(K.key, json_build_object(
		'application_name', S.application_name,
		'replication_id', S.replication_id,
		'flush_lag', S.flush_lag,
		'replay_lag', S.replay_lag,
		'write_lag', S.write_lag
	))
FROM S
CROSS JOIN LATERAL (
	SELECT S.replication_id AS key
	UNION
	SELECT S.application_name
	WHERE S.application_name NOT IN (SELECT other.replication_id FROM S AS other)
) K
