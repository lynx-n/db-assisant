package constant

import "time"

const (
	DB_TYPE_MYSQL   = "MySQL"
	DB_TYPE_MONGODB = "MongoDB"

	DEPLOYMENT_MODE_REPLSET = "REPLSET"
	DEPLOYMENT_MODE_SHARD   = "SHARD"

	DEFAULT_MYSQL_PORT             = 3306
	DEFAULT_MYSQL_ENGINE_VERSION   = "8.0"
	DEFAULT_INSTANCE_ADMIN_ACCOUNT = "root"
)

const (
	ACCOUNT_QUERY_TYPE       = "db_query"
	ACCOUNT_CHANGE_TYPE      = "db_change"
	ACCOUNT_ADMIN_TYPE       = "admin"
	ACCOUNT_BUSINESS_R_TYPE  = "business_r"
	ACCOUNT_BUSINESS_RW_TYPE = "business_rw"
)

const (
	ACCOUNT_CATEGORY_BUSINESS = "business"
	ACCOUNT_CATEGORY_SYS      = "sys"

	ACCOUNT_LIFECYCLE_ACTIVE   = "active"
	ACCOUNT_LIFECYCLE_DISABLED = "disabled"

	DEFAULT_SYSTEM_ACCOUNT_ROTATION_MONTHS = 6
	SYSTEM_ACCOUNT_ROTATION_RETRY          = time.Hour
)

const (
	GLOBAL_PRIVILEGES_ALL = "*"
)

const (
	SQL_QUERY_ALL_SCHEMA         = "SELECT s.schema_name as schemaName,s.default_character_set_name as defaultCharacterSet_name,s.default_collation_name as defaultCollationName, SUM(t.data_length + t.index_length) AS schemaSize FROM   information_schema.schemata s LEFT JOIN information_schema.tables t ON   s.schema_name = t.table_schema WHERE   s.schema_name NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys') GROUP BY   s.schema_name,   s.default_character_set_name, s.default_collation_name;"
	SQL_QUERY_SCHEMAS_FOR_MANAGE = "SELECT s.schema_name AS schemaName, s.default_character_set_name AS charset, s.default_collation_name AS collation, COUNT(t.table_name) AS tables, COALESCE(SUM(t.data_length + t.index_length), 0) AS sizeBytes FROM information_schema.schemata s LEFT JOIN information_schema.tables t ON t.table_schema = s.schema_name WHERE s.schema_name NOT IN ('information_schema','mysql','performance_schema','sys','__cdb_recycle_bin__') GROUP BY s.schema_name, s.default_character_set_name, s.default_collation_name ORDER BY s.schema_name"
	SQL_QUERY_SCHEMA             = "SELECT s.schema_name as schemaName,s.default_character_set_name as defaultCharacterSet_name,s.default_collation_name as defaultCollationName FROM   information_schema.schemata s WHERE   s.schema_name = %s "
	SQL_QUERY_TABLE              = "SELECT table_name AS tableName, table_comment AS tableComment, table_rows AS tableRows, avg_row_length AS avgRowLength, data_length AS dataLength, index_length AS indexLength FROM information_schema.tables WHERE table_schema = %s AND table_type = 'BASE TABLE'"
	SQL_QUERY_COLUMN             = "SELECT column_name AS columnName, column_type AS columnType, is_nullable AS isNullable, column_default AS columnDefault, column_comment AS columnComment FROM information_schema.columns WHERE table_schema = %s AND table_name = %s ORDER BY ordinal_position"
	SQL_QUERY_INDEX              = "SELECT index_name AS indexName, column_name AS columnName, non_unique AS nonUnique, index_type AS indexType FROM information_schema.statistics WHERE table_schema = %s AND table_name = %s"
	SQL_QUERY_VIEW               = "SELECT table_name AS viewName, view_definition AS viewDefinition, check_option AS checkOption, is_updatable AS isUpdatable FROM information_schema.views WHERE table_schema = %s"
	SQL_QUERY_FUNC               = "SELECT routine_name AS funcName, data_type AS returnType, routine_definition AS funcDefinition FROM information_schema.routines WHERE routine_schema = %s AND routine_type = 'FUNCTION'"
	SQL_QUERY_TRIGGER            = "SELECT trigger_name AS triggerName, event_object_table AS tableName, action_statement AS triggerDefinition FROM information_schema.triggers WHERE event_object_schema = %s"
	SQL_QUERY_PROC               = "SELECT specific_name AS procName, routine_definition AS procDefinition, created AS createTime FROM information_schema.routines WHERE routine_schema = %s AND routine_type = 'PROCEDURE'"
	SQL_QUERY_ACCOUNT            = "SELECT user AS username,host FROM mysql.user WHERE user = '%s' AND host = '%s' ;"
	SQL_QUERY_ACCOUNT_PRIVILEGES = "SHOW GRANTS FOR '%s'@'%s';"
	SQL_QUERY_TABLE_STRUCTURE    = "SHOW CREATE TABLE '%s';"
)

const (
	META_TYPE_SCHEMA     = "schema"
	META_TYPE_TABLE      = "table"
	META_TYPE_COLUMN     = "column"
	META_TYPE_VIEW       = "view"
	META_TYPE_FUNC       = "func"
	META_TYPE_INDEX      = "index"
	META_TYPE_TRIGGER    = "trigger"
	META_TYPE_PROC       = "proc"
	META_TYPE_PRIVILEGES = "privileges"
)

const (
	DEFAULT_SCHEMA_CHARSET   = "utf8mb4"
	DEFAULT_SCHEMA_COLLATION = "utf8mb4_unicode_ci"

	SQL_CREATE_SCHEMA  = "CREATE SCHEMA IF NOT EXISTS %s DEFAULT CHARACTER SET %s COLLATE %s"
	SQL_CREATE_ACCOUNT = "CREATE USER IF NOT EXISTS '%s'@'%s' IDENTIFIED WITH '%s'  BY '%s';"
	SQL_GRANT_CUSTOM   = "GRANT %s ON %s.* TO '%s'@'%s';"
)
