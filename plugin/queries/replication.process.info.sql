-- The discovery and metric queries must derive replication_id using the same rule.
--
-- replication_id depends only on the sender's own row, so it does not change when other standbys connect or
-- disconnect.
--
-- Expose every row under both identifiers so templates released before {#REPLICATION_ID} can continue looking up
-- metrics by application_name. A legacy application_name key is omitted if it equals another sender's
-- replication_id, so a lookup by replication_id never returns another sender's metrics.
WITH S AS (
	SELECT
		application_name,
		CONCAT(application_name, '@', COALESCE(host(client_addr), 'local')) AS replication_id,
		EXTRACT(epoch FROM COALESCE(flush_lag, '0'::interval)) AS flush_lag,
		EXTRACT(epoch FROM COALESCE(replay_lag, '0'::interval)) AS replay_lag,
		EXTRACT(epoch FROM COALESCE(write_lag, '0'::interval)) AS write_lag
	FROM pg_stat_replication
)
SELECT json_object_agg(K.key, json_build_object(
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
