# PostgreSQL plugin
Provides native Zabbix solution for monitoring PostgreSQL (object-relational database system). 
It can monitor several PostgreSQL instances simultaneously, remote or local to the Zabbix Agent.
Native connection encryption is supported. The plugin keeps connections in the open state to reduce network 
congestion, latency, CPU and memory usage. Best for use in conjunction with the official 
[PostgreSQL template.](https://git.zabbix.com/projects/ZBX/repos/zabbix/browse/templates/db/postgresql_agent2) 
You can extend it or create your template for your specific needs.

## Requirements
- Zabbix agent 2.
- If building from source: Latest or second-latest stable Go version (see go.mod for exact version requirements)

## Supported versions
PostgreSQL versions 14, 15, 16, 17, 18 and 19.

Older versions may work, but are untested and unsupported.

## Plugin setup
*Plugins.PostgreSQL.System.Path* variable needs to be set in Zabbix agent 2 configuration file with the path to the
Postgresql plugin executable. By default the variable is set in **plugin** configuration file *postgresql.conf* and then
included in the **agent** configuration file *zabbix_agent2.conf*.

E.g:
You should add the following option to the **plugin** configuration file:

    Plugins.PostgreSQL.System.Path=/path/to/executable/postgresql

Then the config file needs to be included in the main Zabbix agent 2 config file via the *Include* command.

E.g:
You should add the following option to the **plugin** configuration file:

    Include=/path/to/config/postgresql.conf

## Options
PostgreSQL plugin can be executed on its own with these parameters:
* *-h*, *--help* displays help message
* *-V*, *--version* displays the plugin version and license information

## Configuration
The Zabbix Agent's configuration file is used to configure plugins.

**Plugins.PostgreSQL.CallTimeout** — The maximum time in seconds for waiting when a request has to be done.  

> The value is now *deprecated*, and used only for requests coming from Zabbix servers older than 7.0 version.

*Default value:* equals the global Timeout configuration parameter defined in Zabbix agent 2 configuration file.
*Limits:* 1-30

**Plugins.PostgreSQL.Timeout** — The maximum time in seconds for waiting when a connection has to be established.  

> The value is now *deprecated*, and used only for requests coming from Zabbix servers older than 7.0 version.

*Default value:* equals the global Timeout configuration parameter defined in Zabbix agent 2 configuration file.
*Limits:* 1-30

**Plugins.PostgreSQL.CustomQueriesPath** — Full pathname of a directory containing *.sql* files with custom queries.  
*Default value:* — /usr/local/share/zabbix/custom-queries/postgreSQL (for unix systems)
*Default value:* — *:\Program Files\Zabbix Agent 2\Custom Queries\PostgreSQL (for windows systems, 
where * is drive name taken from programfiles environment variable)

**Plugins.PostgreSQL.CustomQueriesEnabled** — Enables or disables custom query key. (the feature is disabled by default)
*Default value:* — false
*Accepted values:*  true, false

**Plugins.PostgreSQL.KeepAlive** — Sets a time for waiting before unused connections will be closed.  
*Default value:* 300 sec.  
*Limits:* 60-900

**Plugins.PostgreSQL.Sessions.<session_name>.TLSConnect** — Encryption type for PostgreSQL connection. "*" should be replaced with a session name.
*Default value:* 
*Accepted values:*  required, verify_ca, verify_full

**Plugins.PostgreSQL.Sessions.<session_name>.TLSCAFile** — Full pathname of a file containing the top-level CA(s) certificates for PostgreSQL
*Default value:* 

**Plugins.PostgreSQL.Sessions.<session_name>.TLSCertFile** — Full pathname of a file containing the PostgreSQL certificate or certificate chain.
*Default value:* 

**Plugins.PostgreSQL.Sessions.*.TLSKeyFile** — Full pathname of a file containing the PostgreSQL private key.
*Default value:* 

**Plugins.PostgreSQL.Sessions.*.CacheMode** — Cache mode for PostgreSQL connection.
*Default value:* prepare
*Accepted values:*  prepare, describe

**Plugins.PostgreSQL.Sessions.*.ConnectionTimeout** — Specifies the connection timeout for session.
*Default value:* equals the global Timeout configuration parameter defined in Zabbix agent 2 configuration file.

### Configuring connection
A connection can be configured using either keys' parameters or named sessions.     

*Notes*:  
* You can leave any connection parameter empty, a default hard-coded value will be used in the such case.
* TLS information can be passed only from configuration file.
* TLS certificates validation relies on SAN instead of CN, based on https://pkg.go.dev/crypto/x509#Certificate.VerifyHostname
* Embedded URI credentials (userinfo) are forbidden and will be ignored. So, you can't pass the credentials by this: 
  
      pgsql.ping[tcp://user:password@127.0.0.1/postgres] — WRONG  
  
  The correct way is:
    
      pgsql.ping[tcp://127.0.0.1,user,password,postgres]
      
* The only supported network schema for a URI are "tcp" and "unix".  
Examples of valid URIs:
    - tcp://127.0.0.1:5432
    - tcp://localhost
    - localhost
    - unix:/var/run/postgresql/.s.PGSQL.5432 (**Note:** a full socket file path expected, not a socket directory)
    - /var/run/postgresql/.s.PGSQL.5432
      
#### Using keys' parameters
The common parameters for all keys are: [ConnString][,User][,Password][,Database] 
Where ConnString can be either a URI or a session name.   
ConnString will be treated as a URI if no session with the given name is found.  
If you use ConnString as a session name, just skip the rest of the connection parameters.  
 
#### Using named sessions
Named sessions allow you to define specific parameters for each PostgreSQL instance. Currently, these are the
supported parameters: Uri, User, Password, Service, TLSConnect, TLSCAFile, TLSCertFile and TLSKeyFile. 
It's a bit more secure way to store credentials compared to item keys or macros.  

E.g: suppose you have two PostgreSQL instances: "Prod" and "Test". 
You should add the following options to the agent configuration file:   
       
    Plugins.PostgreSQL.Sessions.Prod.Uri=tcp://192.168.1.1:5432
    Plugins.PostgreSQL.Sessions.Prod.User=<UserForProd>
    Plugins.PostgreSQL.Sessions.Prod.Password=<PasswordForProd>
    Plugins.PostgreSQL.Sessions.Prod.Database=proddb
    Plugins.PostgreSQL.Sessions.Prod.TLSConnect=verify_full
    Plugins.PostgreSQL.Sessions.Prod.TLSCAFile=/path/to/ca_file
    Plugins.PostgreSQL.Sessions.Prod.TLSCertFile=/path/to/cert_file
    Plugins.PostgreSQL.Sessions.Prod.TLSKeyFile=/path/to/key_file
    Plugins.PostgreSQL.Sessions.Prod.ConnectionTimeout=10
    
    Plugins.PostgreSQL.Sessions.Test.Uri=tcp://192.168.0.1:5432
    Plugins.PostgreSQL.Sessions.Test.User=<UserForTest>
    Plugins.PostgreSQL.Sessions.Test.Password=<PasswordForTest>
    Plugins.PostgreSQL.Sessions.Test.Service=testdb
    Plugins.PostgreSQL.Sessions.Test.TLSConnect=verify_ca
    Plugins.PostgreSQL.Sessions.Test.TLSCAFile=/path/to/test/ca_file
    Plugins.PostgreSQL.Sessions.Test.TLSCertFile=/path/to/test/cert_file
    Plugins.PostgreSQL.Sessions.Test.TLSKeyFile=/path/to/test/key_file
    Plugins.PostgreSQL.Sessions.Test.ConnectionTimeout=30

Then you will be able to use these names as the 1st parameter (ConnString) in keys instead of URIs, e.g:

    pgsql.ping[Prod]
    pgsql.ping[Test]

*Note*: sessions names are case-sensitive, the first letter of a name must be upper-cased.

## Supported keys
**pgsql.archive[\<commonParams\>]** — returns info about archive files.  
*Returns:* Result of the
```sql
SELECT row_to_json(T)
FROM (SELECT archived_count, failed_count from pg_stat_archiver) T
SELECT row_to_json(T)
FROM ( SELECT count(name) AS count_files ,
coalesce(sum((pg_stat_file('./pg_wal/' || rtrim(ready.name,'.ready'))).size),0) AS size_files
FROM ( SELECT name
FROM pg_ls_dir('./pg_wal/archive_status') name WHERE right( name,6)= '.ready' ) ready) T;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.archive.count_archived_files — number of WAL files that have been successfully archived.
- pgsql.archive.failed_trying_to_archive — number of failed attempts for archiving WAL files.
- pgsql.archive.count_files_to_archive — number of files to archive.
- pgsql.archive.size_files_to_archive — size of files to archive.

**pgsql.autovacum.count[\<commonParams\>]** — number of autovacuum workers.    
*Returns:* Result of the
```sql
SELECT count(*)
FROM pg_catalog.pg_stat_activity
WHERE backend_type = 'autovacuum worker'
AND state <> 'idle'
AND pid <> pg_catalog.pg_backend_pid()
```
> SQL query.

**pgsql.bgwriter[\<commonParams\>]** — statistics about the background writer process's activity.  
*Returns:* 
 - For PostgreSQL < 17
```sql
SELECT row_to_json(T)
FROM (
    SELECT
        checkpoints_timed,
        checkpoints_req,
        checkpoint_write_time,
        checkpoint_sync_time,
        buffers_checkpoint,
        buffers_clean,
        maxwritten_clean,
        buffers_backend,
        buffers_backend_fsync,
        buffers_alloc
    FROM pg_catalog.pg_stat_bgwriter
) T;
```
 - For PostgreSQL 17 and above
```sql
SELECT row_to_json(T)
FROM (
    SELECT  
        psc.num_timed AS checkpoints_timed,
        psc.num_requested AS checkpoints_req,
        psc.write_time AS checkpoint_write_time,
        psc.sync_time AS checkpoint_sync_time,
        psc.buffers_written AS buffers_checkpoint,
        psb.buffers_clean AS buffers_clean,
        psb.maxwritten_clean AS maxwritten_clean,
        psb.buffers_alloc AS buffers_alloc
    FROM 
        pg_catalog.pg_stat_checkpointer AS psc, 
        pg_catalog.pg_stat_bgwriter AS psb
) T;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.bgwriter.buffers_alloc — number of buffers allocated.
- pgsql.bgwriter.buffers_backend — number of buffers written directly by a backend.
- pgsql.bgwriter.maxwritten_clean — number of times the background writer stopped a cleaning scan because it had written
 too many buffers.
- pgsql.bgwriter.buffers_backend_fsync — number of times a backend had to execute its own fsync call (normally the 
background writer handles those even when the backend does its own write).
- pgsql.bgwriter.buffers_clean — number of buffers written by the background writer.
- pgsql.bgwriter.buffers_checkpoint — number of buffers written during checkpoints.
- pgsql.bgwriter.checkpoints_timed — number of scheduled checkpoints that have been performed.
- pgsql.bgwriter.checkpoints_req — number of requested checkpoints that have been performed.
- pgsql.bgwriter.checkpoint_write_time — total amount of time has been spent in the portion of checkpoint processing 
where files are written to disk, in milliseconds.
- pgsql.bgwriter.sync_time — total amount of time has been spent in the portion of checkpoint processing where files
are synchronized to disk.

**pgsql.cache.hit[\<commonParams\>]** — cache hit rate.  
*Returns:* Result of the
```sql
SELECT round(sum(blks_hit)*100/sum(blks_hit+blks_read), 2)
FROM pg_catalog.pg_stat_database;
```
> SQL query in percentage.

**pgsql.connections[\<commonParams\>]** — connections by types.  
*Returns:* Result of the
```sql
SELECT row_to_json(T)
FROM (
SELECT
sum(CASE WHEN state = 'active' THEN 1 ELSE 0 END) AS active,
sum(CASE WHEN state = 'idle' THEN 1 ELSE 0 END) AS idle,
sum(CASE WHEN state = 'idle in transaction' THEN 1 ELSE 0 END) AS idle_in_transaction,
sum(CASE WHEN state = 'idle in transaction (aborted)' THEN 1 ELSE 0 END) AS idle_in_transaction_aborted,
sum(CASE WHEN state = 'fastpath function call' THEN 1 ELSE 0 END) AS fastpath_function_call,
count(*) AS total,
count(*)*100/(SELECT current_setting('max_connections')::int) AS total_pct,
sum(CASE WHEN wait_event IS NOT NULL THEN 1 ELSE 0 END) AS waiting,
(SELECT count(*) FROM pg_prepared_xacts) AS prepared
FROM pg_stat_activity
WHERE datid is not NULL) T;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of pgsql.connections:
- pgsql.connections.active — the backend is executing a query.
- pgsql.connections.fastpath_function_call — the backend is executing a fast-path function.
- pgsql.connections.idle — the backend is waiting for a new client command.
- pgsql.connections.idle_in_transaction — the backend is in a transaction, but is not currently executing a query.
- pgsql.connections.prepared — number of prepared connections.
- pgsql.connections.total — total number of connection.
- pgsql.connections.total_pct — percentage of total connections in respect to ‘max_connections’ setting of PostgreSQL 
server.
- pgsql.connections.waiting — number of waiting connections.
- pgsql.connections.idle_in_transaction_aborted — This state is similar to idle in transaction, except one of the 
statements in the transaction caused an error.

**pgsql.custom.query[\<commonParams\>,queryName[,args...]]** — Returns result of a custom query.  
*Parameters:*  
queryName (required) — name of a custom query (must be equal to a name of a sql file without an extension).  
args (optional) — one or more arguments to pass to a query.

**pgsql.dbstat[\<commonParams\>]** — statistics per database. Used in databases discovery.      
*Returns:* Result of the
```sql
SELECT
json_object_agg(coalesce (datname,'null'), row_to_json(T))
FROM (
SELECT
datname
, numbackends as numbackends
, xact_commit as xact_commit
, xact_rollback as xact_rollback
, blks_read as blks_read
, blks_hit as blks_hit
, tup_returned as tup_returned
, tup_fetched as tup_fetched
, tup_inserted as tup_inserted
, tup_updated as tup_updated
, tup_deleted as tup_deleted
, conflicts as conflicts
, temp_files as temp_files
, temp_bytes as temp_bytes
, deadlocks as deadlocks
, %s as checksum_failures
, blk_read_time as blk_read_time
, blk_write_time as blk_write_time
FROM pg_catalog.pg_stat_database
) T;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.dbstat.numbackends["{#DBNAME}"] — number of backends currently connected to this database.
- pgsql.dbstat.sum.blk_read_time["{#DBNAME}"] — time spent reading data file blocks by backends in this database, 
in milliseconds. 
- pgsql.dbstat.sum.blk_write_time["{#DBNAME}"] — time spent writing data file blocks by backends in this database, 
in milliseconds. 
- pgsql.dbstat.sum.checksum_failures["{#DBNAME}"] — number of data page checksum failures detected (or on a shared 
object), or NULL if data checksums are not enabled (PostgreSQL version 12 only). 
- pgsql.dbstat.blks_read.rate["{#DBNAME}"] — number of disk blocks read in this database. 
- pgsql.dbstat.deadlocks.rate["{#DBNAME}"] — number of deadlocks detected in this database. 
- pgsql.dbstat.blks_hit.rate["{#DBNAME}"] — number of times disk blocks were found already in the buffer cache, so that 
a read was not necessary (this only includes hits in the PostgreSQL Pro buffer cache, not the operating system's file 
system cache).
- pgsql.dbstat.xact_rollback.rate["{#DBNAME}"] — number of transactions in this database that have been rolled back. 
- pgsql.dbstat.xact_commit.rate["{#DBNAME}"] — number of transactions in this database that have been committed. 
- pgsql.dbstat.tup_updated.rate["{#DBNAME}"] — number of rows updated by queries in this database. 
- pgsql.dbstat.tup_returned.rate["{#DBNAME}"] — number of rows returned by queries in this database. 
- pgsql.dbstat.tup_inserted.rate["{#DBNAME}"] — number of rows inserted by queries in this database. 
- pgsql.dbstat.tup_fetched.rate["{#DBNAME}"] — number of rows fetched by queries in this database. 
- pgsql.dbstat.tup_deleted.rate["{#DBNAME}"] — number of rows deleted by queries in this database. 
- pgsql.dbstat.conflicts.rate["{#DBNAME}"] — number of queries canceled due to conflicts with recovery in this database.
Conflicts occur only on standby servers; see pg_stat_database_conflicts for details.
- pgsql.dbstat.temp_files.rate["{#DBNAME}"] — number of temporary files created by queries in this database. 
All temporary files are counted, regardless of why the temporary file was created (e.g., sorting or hashing), and 
regardless of the log_temp_files setting.
- pgsql.dbstat.temp_bytes.rate["{#DBNAME}"] — total amount of data written to temporary files by queries in this 
database. All temporary files are counted, regardless of why the temporary file was created, and regardless of the 
log_temp_files setting.

**pgsql.dbstat.sum[\<commonParams\>]** — statistics for all databases combined.      
*Returns:* Result of the
```sql
SELECT row_to_json (T)
FROM (
SELECT
sum(numbackends) as numbackends
, sum(xact_commit) as xact_commit
, sum(xact_rollback) as xact_rollback
, sum(blks_read) as blks_read
, sum(blks_hit) as blks_hit
, sum(tup_returned) as tup_returned
, sum(tup_fetched) as tup_fetched
, sum(tup_inserted) as tup_inserted
, sum(tup_updated) as tup_updated
, sum(tup_deleted) as tup_deleted
, sum(conflicts) as conflicts
, sum(temp_files) as temp_files
, sum(temp_bytes) as temp_bytes
, sum(deadlocks) as deadlocks
, sum(checksum_failures) as checksum_failures
, sum(blk_read_time) as blk_read_time
, sum(blk_write_time) as blk_write_time
FROM pg_catalog.pg_stat_database
) T
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.dbstat.numbackends — number of backends currently connected to this database.
- pgsql.dbstat.sum.blk_read_time — time spent reading data file blocks by backends in this database, in milliseconds.
- pgsql.dbstat.sum.blk_write_time — time spent writing data file blocks by backends in this database, in milliseconds.
- pgsql.dbstat.sum.checksum_failures — number of data page checksum failures detected (or on a shared object), or NULL 
if data checksums are not enabled (PostgreSQL version 12 only).
- pgsql.dbstat.sum.xact_commit — number of transactions in this database that have been committed.
- pgsql.dbstat.sum.conflicts — number of queries canceled due to conflicts with recovery in this database. 
Conflicts occur only on standby servers; see pg_stat_database_conflicts for details.
- pgsql.dbstat.sum.deadlocks — number of deadlocks detected in this database.
- pgsql.dbstat.sum.blks_read — number of disk blocks read in this database.
- pgsql.dbstat.sum.blks_hit — number of times disk blocks were found already in the buffer cache, so that a read was not
necessary (this only includes hits in the PostgreSQL Pro buffer cache, not the operating system's file system cache).
- pgsql.dbstat.sum.temp_bytes — total amount of data written to temporary files by queries in this database. All 
temporary files are counted, regardless of why the temporary file was created, and regardless of the log_temp_files 
setting.
- pgsql.dbstat.sum.temp_files — number of temporary files created by queries in this database. All temporary files are 
counted, regardless of why the temporary file was created (e.g., sorting or hashing), and regardless of the 
log_temp_files setting.
- pgsql.dbstat.sum.xact_rollback — number of transactions in this database that have been rolled back.
- pgsql.dbstat.sum.tup_deleted — number of rows deleted by queries in this database.
- pgsql.dbstat.sum.tup_fetched — number of rows fetched by queries in this database.
- pgsql.dbstat.sum.tup_inserted — number of rows inserted by queries in this database.
- pgsql.dbstat.sum.tup_returned — number of rows returned by queries in this database.
- pgsql.dbstat.sum.tup_updated — number of rows updated by queries in this database.

**pgsql.db.age[\<commonParams\>]** — age of the oldest xid for the specific database. Used in databases discovery.  
*Returns:* Result of the
```sql
SELECT age(datfrozenxid)
FROM pg_catalog.pg_database
WHERE datistemplate = false
AND datname = <dbName>
```
> SQL query for specific database in transactions.

**pgsql.db.bloating_tables[\<commonParams\>]** — number of bloating tables per database. Used in databases discovery.  
*Returns:* Result of the
```sql
SELECT count(*)
FROM pg_catalog.pg_stat_all_tables
WHERE (n_dead_tup/(n_live_tup+n_dead_tup)::float8) > 0.2
AND (n_live_tup+n_dead_tup) > 50;
```
> SQL query.

Result of this query differs depending on the database to which agent is currently connected.

**pgsql.db.discovery[\<commonParams\>]** — Databases discovery.  
*Returns:* Result of the
```sql
SELECT json_build_object('data',json_agg(json_build_object('{#DBNAME}',d.datname)))
FROM pg_database
WHERE NOT datistemplate
AND datallowconn;
```
> SQL query in LLD JSON format.

**pgsql.db.size[\<commonParams\>]** — database size in bytes. Used in databases discovery.  
*Returns:* Result of the
```sql
SELECT pg_database_size(datname::text)
FROM pg_catalog.pg_database
WHERE datistemplate = false
AND datname = <dbName>;
```
> SQL query for specific database in bytes.

**pgsql.locks[\<commonParams\>]** — locks statistics per database. Used in databases discovery.  
*Returns:* Result of the
```sql
WITH T AS
(SELECT
db.datname dbname,
lower(replace(Q.mode, 'Lock', '')) AS MODE,
coalesce(T.qty, 0) val
FROM pg_database db
JOIN (
VALUES ('AccessShareLock') ,('RowShareLock') ,('RowExclusiveLock') ,('ShareUpdateExclusiveLock') ,('ShareLock') ,('ShareRowExclusiveLock') ,('ExclusiveLock') ,('AccessExclusiveLock')) Q(MODE) ON TRUE NATURAL
LEFT JOIN
(SELECT datname,
MODE,
count(MODE) qty
FROM pg_locks lc
RIGHT JOIN pg_database db ON db.oid = lc.database
GROUP BY 1, 2) T
WHERE NOT db.datistemplate
ORDER BY 1, 2)
SELECT json_object_agg(dbname, row_to_json(T2))
FROM
(SELECT dbname,
sum(val) AS total,
sum(CASE
WHEN MODE = 'accessexclusive' THEN val
END) AS accessexclusive,
sum (CASE
WHEN MODE = 'accessshare' THEN val
END) AS accessshare,
sum(CASE
WHEN MODE = 'exclusive' THEN val
END) AS EXCLUSIVE,
sum(CASE
WHEN MODE = 'rowexclusive' THEN val
END) AS rowexclusive,
sum(CASE
WHEN MODE = 'rowshare' THEN val
END) AS rowshare,
sum(CASE
WHEN MODE = 'share' THEN val
END) AS SHARE,
sum(CASE
WHEN MODE = 'sharerowexclusive' THEN val
END) AS sharerowexclusive,
sum(CASE
WHEN MODE = 'shareupdateexclusive' THEN val
END) AS shareupdateexclusive
FROM T
GROUP BY dbname) T2;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.locks.shareupdateexclusive["{#DBNAME}"] — number of share update exclusive locks.
- pgsql.locks.accessexclusive["{#DBNAME}"] — number of access exclusive locks.
- pgsql.locks.accessshare["{#DBNAME}"] — number of access share locks.
- pgsql.locks.exclusive["{#DBNAME}"] — number of exclusive locks.
- pgsql.locks.rowexclusive["{#DBNAME}"] — number of row exclusive locks.
- pgsql.locks.rowshare["{#DBNAME}"] — number of row share locks.
- pgsql.locks.share["{#DBNAME}"] — number of share locks.
- pgsql.locks.sharerowexclusive["{#DBNAME}"] — number of share row exclusive locks.

**pgsql.pgsql.oldest.xid[\<commonParams\>]** — PostgreSQL age of the oldest XID.  
*Returns:* Result of the
```sql
SELECT greatest(max(age(backend_xmin)), max(age(backend_xid)))
FROM pg_catalog.pg_stat_activity" SQL query.
```

**pgsql.ping[\<commonParams\>]** — tests whether a connection is alive or not.  
*Returns:*
- "1" if the connection is alive.
- "0" if the connection is broken (returned if there was any error during the test, including AUTH and configuration issues).

**pgsql.queries[\<commonParams\>,TimePeriod]** - queries metrics by execution time.
*Parameters:*  
TimePeriod (required) — execution time limit for count of slow queries. (must be an integer, must be greater than 0).

*Returns:* Result of the
```sql
WITH T AS
(SELECT db.datname,
coalesce(T.query_time_max, 0) query_time_max,
coalesce(T.tx_time_max, 0) tx_time_max,
coalesce(T.mro_time_max, 0) mro_time_max,
coalesce(T.query_time_sum, 0) query_time_sum,
coalesce(T.tx_time_sum, 0) tx_time_sum,
coalesce(T.mro_time_sum, 0) mro_time_sum,
coalesce(T.query_slow_count, 0) query_slow_count,
coalesce(T.tx_slow_count, 0) tx_slow_count,
coalesce(T.mro_slow_count, 0) mro_slow_count
FROM pg_database db NATURAL
LEFT JOIN (
SELECT datname,
extract(epoch FROM now())::integer ts,
coalesce(max(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle', 'idle in transaction', 'idle in transaction (aborted)') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) query_time_max,
coalesce(max(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) tx_time_max,
coalesce(max(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle') AND query ~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) mro_time_max,
coalesce(sum(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle', 'idle in transaction', 'idle in transaction (aborted)') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) query_time_sum,
coalesce(sum(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) tx_time_sum,
coalesce(sum(extract('epoch' FROM (clock_timestamp() - query_start))::integer * (state NOT IN ('idle') AND query ~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) mro_time_sum,
coalesce(sum((extract('epoch' FROM (clock_timestamp() - query_start)) > %d)::integer * (state NOT IN ('idle', 'idle in transaction', 'idle in transaction (aborted)') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) query_slow_count,
coalesce(sum((extract('epoch' FROM (clock_timestamp() - query_start)) > %d)::integer * (state NOT IN ('idle') AND query !~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) tx_slow_count,
coalesce(sum((extract('epoch' FROM (clock_timestamp() - query_start)) > %d)::integer * (state NOT IN ('idle') AND query ~* E'^(\\s*(--[^\\n]*\\n|/\\*.*\\*/|\\n))*(autovacuum|VACUUM|ANALYZE|REINDEX|CLUSTER|CREATE|ALTER|TRUNCATE|DROP)')::integer), 0) mro_slow_count
FROM pg_stat_activity
WHERE pid <> pg_backend_pid()
GROUP BY 1) T
WHERE NOT db.datistemplate )
SELECT json_object_agg(datname, row_to_json(T))
FROM T
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.queries.mro.time_max["{#DBNAME}"] - max maintenance query time.
- pgsql.queries.query.time_max["{#DBNAME}"] - max query time.
- pgsql.queries.tx.time_max["{#DBNAME}"] - max transaction query time.
- pgsql.queries.mro.slow_count["{#DBNAME}"] - slow maintenance query count.
- pgsql.queries.query.slow_count["{#DBNAME}"] - slow query count.
- pgsql.queries.tx.slow_count["{#DBNAME}"] - slow transaction query count.
- pgsql.queries.mro.time_sum["{#DBNAME}"]  - sum maintenance query time.
- pgsql.queries.query.time_sum["{#DBNAME}"] - sum query time.
- pgsql.queries.tx.time_sum["{#DBNAME}"] - sum transaction query time.

**pgsql.replication.count[\<commonParams\>]** — number of standby servers.  
*Returns:* Result of the
```sql
SELECT count(*) FROM pg_stat_replication
```
> SQL query.

**pgsql.replication_lag.b[\<commonParams\>]** — replication lag in bytes.  
*Returns:* Result of the
```sql
SELECT pg_catalog.pg_wal_lsn_diff (received_lsn, pg_last_wal_replay_lsn())
FROM pg_stat_wal_receiver;
```
> SQL query in bytes

**pgsql.replication_lag.sec[\<commonParams\>]** — replication lag in seconds.  
*Returns:* Result of the
```sql
SELECT
CASE
WHEN pg_last_wal_receive_lsn() = pg_last_wal_replay_lsn() THEN 0
ELSE
COALESCE(EXTRACT(EPOCH FROM now() - pg_last_xact_replay_timestamp())::integer, 0)
END as lag
```
> SQL query in seconds.

**pgsql.replication.recovery_role[\<commonParams\>]** — recovery status.    
*Returns:*
- 1 — recovery is still in progress (standby mode)
- 0 — master mode.

**pgsql.replication.status[\<commonParams\>]** — status of replication.  
*Returns:*
- 0 — streaming is down
- 1 — streaming is up
- 2 — mastermode

**pgsql.replication.process[\<commonParams\>]** — flush lag, write lag and replay lag per each sender process.
*Returns:* Result of the
```sql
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
```

Metrics are available under both `replication_id` and `application_name` for compatibility with older templates.
An `application_name` key is omitted if it equals another sender's `replication_id`.

**pgsql.replication.process.discovery[\<commonParams\>]** — replication process discovery.
*Returns:* Result of the
```sql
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
```

Use `{#REPLICATION_ID}` to look up a sender's metrics. The identifier has the form `<application_name>@<client_addr>`,
for example `walreceiver@192.0.2.10`, and depends only on the sender itself, so it does not change when other standbys
connect or disconnect. For Unix-socket replication connections, `{#CLIENT_ADDR}` is empty and the identifier uses
`local`, for example `walreceiver@local`.

Templates that change item prototype keys from `{#APPLICATION_NAME}` to `{#REPLICATION_ID}` keep existing items and
their history, because Zabbix server matches already discovered items by the previous prototype key, which is resolved
with `{#APPLICATION_NAME}`.

`{#PID}` identifies the current WAL sender process and can change after a reconnect; it is not part of the replication
identifier. Legacy lookups by a duplicate application name remain ambiguous.

**Choosing between `{#APPLICATION_NAME}` and `{#REPLICATION_ID}`**

`{#REPLICATION_ID}` contains the standby's address as seen by the primary. When that address changes, for example
after a Kubernetes pod restart, a DHCP lease change, a move to another host, or a switch between TCP and a Unix socket,
the identifier changes too, and Zabbix creates a new item instead of continuing the existing item's history.

`{#APPLICATION_NAME}` does not depend on the address, but standbys that keep the default `walreceiver` name, or share
any other name, cannot be told apart by it.

- Use `{#APPLICATION_NAME}` when every standby has a distinct, stable `application_name`. High-availability setups
  such as Patroni or Kubernetes operators usually configure one per instance.
- Use `{#REPLICATION_ID}` when standbys share an `application_name` and connect from stable addresses.

The metrics of `pgsql.replication.process` are available under both identifiers, so a template can let users choose
one per host, for example with a user macro that replaces `{#REPLICATION_ID}` with `{#APPLICATION_NAME}` in
discovery preprocessing. Changing the choice later changes the item keys of all replication items on that host.

Both keys require the monitoring user to have the `pg_monitor` or `pg_read_all_stats` role. Otherwise, PostgreSQL hides
the WAL sender state and lag, even for senders that belong to the monitoring user, and the client address of other
roles' senders. In that case, the keys return an error instead of non-unique identifiers or zero lag values.

**Known limitation: duplicate standby identities**

Replication identifiers are calculated from the sender connections visible in the monitored primary's
`pg_stat_replication`. If two or more standbys connected to that primary share both `application_name` and
`client_addr`, they receive the same `{#REPLICATION_ID}`. The address is the standby's client address as seen
by the primary, not the primary's own address.

This can occur when multiple standby instances run on one host, when their connections share a NAT address,
or when they connect through Unix sockets. All Unix-socket connections have a NULL `client_addr`, represented
as `local` in the identifier, so duplicate application names also collide in that case.

The discovery output cannot identify these standbys separately, and their individual lag metrics cannot be
reliably distinguished. This is a known limitation; the plugin does not automatically resolve the collision.
To avoid it, assign each standby a distinct, stable `application_name` in its existing `primary_conninfo`
and reload its PostgreSQL configuration. Distinct names also allow identifying standbys by `{#APPLICATION_NAME}`,
which does not change when a standby's address changes.

Two independent clusters do not collide merely because their primaries share an IP address or their standbys
use the same application names. Each monitored primary has its own replication statistics and query results;
for example, primaries at the same IP address on different ports are queried separately. The limitation above
concerns indistinguishable sender connections within one primary's query result.

**pgsql.uptime[\<commonParams\>]** — PostgreSQL uptime, in milliseconds.  
*Returns:* Result of the
```sql
SELECT date_part('epoch', now() - pg_postmaster_start_time());
```
> SQL query in ms.

**pgsql.wal.stat[\<commonParams\>]** — returns WAL statistics.  
*Returns:* Result of the
```sql
SELECT row_to_json(T)
FROM (
SELECT
pg_wal_lsn_diff(pg_current_wal_lsn(),'0/00000000') AS WRITE,
count(*)
FROM pg_ls_waldir() AS COUNT
) T;
```
> SQL query JSON format.

Then JSON is proceeded by dependent items of:
- pgsql.wal.count — number of wal files.
- pgsql.wal.write — wal lsn used, in bytes.

## Custom queries
It's possible to extend functionality of the plugin using user-defined queries. To do that you should place all your
queries in a directory specified in Plugins.PostgreSQL.CustomQueriesPath (there is no default path) as *.sql files.
For example, you have a tree:

    /etc/zabbix/postgresql/sql/  
    ├── long_tx.sql
    ├── payment.sql    
    └── top_proc.sql
     
You should set Plugins.PostgreSQL.CustomQueriesPath=/etc/zabbix/postgresql/sql     
     
So, when the queries are in place, you can execute them:
  
    pgsql.custom.query[<commonParams>,top_proc]  
    pgsql.custom.query[<commonParams>,long_tx,600]
          
You can pass as many parameters to a query as you need.   
The syntax for placeholder parameters uses "$#", where "#" is an index number of a parameter.   
E.g: 
```
/* payment.sql */

SELECT 
    amount 
FROM 
    payment 
WHERE
    user = $1
    AND service_id = $2
    AND date = $3
``` 

    pgsql.custom.query[<commonParams>,payment,"John Doe",1,"10/25/2020"]

## Troubleshooting
The plugin uses Zabbix agent's logs. You can increase debugging level of Zabbix Agent if you need more details about 
what is happening.
