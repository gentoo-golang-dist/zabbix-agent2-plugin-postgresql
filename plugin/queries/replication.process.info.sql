-- The discovery and metric queries must derive replication_id using the same rule.
--
-- Keep replication_id equal to application_name when that name is unique. Therefore, a template changed from
-- {#APPLICATION_NAME} to {#REPLICATION_ID} produces the same item key and Zabbix retains the existing item ID and
-- history. Only duplicate application names receive a composite ID because their old item identity was ambiguous.
--
-- Expose every row under both identifiers so templates released before {#REPLICATION_ID} can continue looking up
-- metrics by application_name. UNION emits only one key when application_name and replication_id are equal.
SELECT json_object_agg(K.key, row_to_json(T))
FROM (
	SELECT
		application_name,
		CASE
			WHEN COUNT(*) OVER (PARTITION BY application_name) = 1 THEN application_name
			ELSE CONCAT('__zbx_replication_id__:client:', application_name, '@',
				COALESCE(host(client_addr), 'local'))
		END AS replication_id,
		EXTRACT(epoch FROM COALESCE(flush_lag, '0'::interval)) AS flush_lag,
		EXTRACT(epoch FROM COALESCE(replay_lag, '0'::interval)) AS replay_lag,
		EXTRACT(epoch FROM COALESCE(write_lag, '0'::interval)) AS write_lag
	FROM pg_stat_replication
) T
CROSS JOIN LATERAL (
	SELECT application_name AS key
	UNION
	SELECT replication_id
) K
