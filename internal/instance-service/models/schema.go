package model

import (
	"gorm.io/gorm"
)

type SchemaQueryParams struct {
	ID         string `json:"id"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
	InstanceID string `json:"instanceId"`
	SchemaName string `json:"schemaName"`
}

type Schema struct {
	ID          string `gorm:"column:id;primaryKey" json:"id"`         // 实例ID
	InstanceID  string `gorm:"column:instance_id" json:"instanceId"`   // 关联的实例ID
	SchemaName  string `gorm:"column:schema_name" json:"schemaName"`   // schema名称
	Charset     string `gorm:"column:charset" json:"charset"`          // 字符集
	Collation   string `gorm:"column:collation" json:"collation"`      // 排序规则
	Tables      int    `gorm:"column:tables" json:"tables"`            // 表数量
	Size        string `gorm:"column:size" json:"size"`                // 大小
	CreatedTime string `gorm:"column:created_time" json:"createdTime"` // 创建时间
	UpdatedTime string `gorm:"column:updated_time" json:"updatedTime"` // 更新时间
}

// SchemaMeta 结构体
type SchemaMeta struct {
	SchemaName              string `json:"schemaName"`
	DefaultCharacterSetName string `json:"defaultCharacterSetName"`
	DefaultCollationName    string `json:"defaultCollationName"`
	SchemaSize              string `gorm:"column:schemaSize"`
}

// SchemaRepository 数据访问对象
type SchemaRepository struct {
	db *gorm.DB
}
type Column struct {
	TableCatalog           string `json:"table_catalog"`
	TableSchema            string `json:"table_schema"`
	TableName              string `json:"table_name"`
	ColumnName             string `json:"column_name"`
	OrdinalPosition        int    `json:"ordinal_position"`
	ColumnDefault          string `json:"column_default"`
	IsNullable             string `json:"is_nullable"`
	DataType               string `json:"data_type"`
	CharacterMaximumLength int    `json:"character_maximum_length"`
	CharacterOctetLength   int    `json:"character_octet_length"`
	NumericPrecision       int    `json:"numeric_precision"`
	NumericScale           int    `json:"numeric_scale"`
	DatetimePrecision      int    `json:"datetime_precision"`
	CharacterSetName       string `json:"character_set_name"`
	CollationName          string `json:"collation_name"`
	ColumnType             string `json:"column_type"`
	ColumnKey              string `json:"column_key"`
	Extra                  string `json:"extra"`
	Privileges             string `json:"privileges"`
	ColumnComment          string `json:"column_comment"`
}

type Table struct {
	TableCatalog   string `json:"table_catalog"`
	TableSchema    string `json:"table_schema"`
	TableName      string `json:"table_name"`
	TableType      string `json:"table_type"`
	Engine         string `json:"engine"`
	Version        int    `json:"version"`
	RowFormat      string `json:"row_format"`
	TableRows      int    `json:"table_rows"`
	AvgRowLength   int    `json:"avg_row_length"`
	DataLength     int    `json:"data_length"`
	MaxDataLength  int    `json:"max_data_length"`
	IndexLength    int    `json:"index_length"`
	DataFree       int    `json:"data_free"`
	AutoIncrement  int    `json:"auto_increment"`
	CreateTime     string `json:"create_time"`
	UpdateTime     string `json:"update_time"`
	CheckTime      string `json:"check_time"`
	TableCollation string `json:"table_collation"`
	Checksum       int    `json:"checksum"`
	CreateOptions  string `json:"create_options"`
	TableComment   string `json:"table_comment"`
}

type Index struct {
	TableCatalog string `json:"table_catalog"`
	TableSchema  string `json:"table_schema"`
	TableName    string `json:"table_name"`
	NonUnique    int    `json:"non_unique"`
	IndexSchema  string `json:"index_schema"`
	IndexName    string `json:"index_name"`
	SeqInIndex   int    `json:"seq_in_index"`
	ColumnName   string `json:"column_name"`
	Collation    string `json:"collation"`
	Cardinality  int    `json:"cardinality"`
	SubPart      int    `json:"sub_part"`
	Packed       string `json:"packed"`
	Nullable     string `json:"nullable"`
	IndexType    string `json:"index_type"`
	Comment      string `json:"comment"`
}

type View struct {
	TableCatalog        string `json:"table_catalog"`
	TableSchema         string `json:"table_schema"`
	TableName           string `json:"table_name"`
	ViewDefinition      string `json:"view_definition"`
	CheckOption         string `json:"check_option"`
	IsUpdatable         string `json:"is_updatable"`
	Definer             string `json:"definer"`
	SecurityType        string `json:"security_type"`
	CharacterSetClient  string `json:"character_set_client"`
	CollationConnection string `json:"collation_connection"`
}

type Function struct {
	SpecificCatalog        string `json:"specific_catalog"`
	SpecificSchema         string `json:"specific_schema"`
	SpecificName           string `json:"specific_name"`
	RoutineCatalog         string `json:"routine_catalog"`
	RoutineSchema          string `json:"routine_schema"`
	RoutineName            string `json:"routine_name"`
	RoutineType            string `json:"routine_type"`
	DataType               string `json:"data_type"`
	CharacterMaximumLength int    `json:"character_maximum_length"`
	CharacterOctetLength   int    `json:"character_octet_length"`
	NumericPrecision       int    `json:"numeric_precision"`
	NumericScale           int    `json:"numeric_scale"`
	DatetimePrecision      int    `json:"datetime_precision"`
	CharacterSetName       string `json:"character_set_name"`
	CollationName          string `json:"collation_name"`
	DTDIdentifier          string `json:"dtd_identifier"`
	RoutineBody            string `json:"routine_body"`
	RoutineDefinition      string `json:"routine_definition"`
	ExternalName           string `json:"external_name"`
	ExternalLanguage       string `json:"external_language"`
	ParameterStyle         string `json:"parameter_style"`
	IsDeterministic        string `json:"is_deterministic"`
	SqlDataAccess          string `json:"sql_data_access"`
	SqlPath                string `json:"sql_path"`
	SecurityType           string `json:"security_type"`
	Created                string `json:"created"`
	LastAltered            string `json:"last_altered"`
	SqlMode                string `json:"sql_mode"`
	RoutineComment         string `json:"routine_comment"`
	Definer                string `json:"definer"`
	CharacterSetClient     string `json:"character_set_client"`
	CollationConnection    string `json:"collation_connection"`
}

type Trigger struct {
	TriggerCatalog          string `json:"trigger_catalog"`
	TriggerSchema           string `json:"trigger_schema"`
	TriggerName             string `json:"trigger_name"`
	EventManipulation       string `json:"event_manipulation"`
	EventObjectCatalog      string `json:"event_object_catalog"`
	EventObjectSchema       string `json:"event_object_schema"`
	EventObjectTable        string `json:"event_object_table"`
	ActionOrder             int    `json:"action_order"`
	ActionCondition         string `json:"action_condition"`
	ActionStatement         string `json:"action_statement"`
	ActionOrientation       string `json:"action_orientation"`
	ActionTiming            string `json:"action_timing"`
	ActionReferenceOldTable string `json:"action_reference_old_table"`
	ActionReferenceNewTable string `json:"action_reference_new_table"`
	ActionReferenceOldRow   string `json:"action_reference_old_row"`
	ActionReferenceNewRow   string `json:"action_reference_new_row"`
	Created                 string `json:"created"`
	SqlMode                 string `json:"sql_mode"`
	Definer                 string `json:"definer"`
	CharacterSetClient      string `json:"character_set_client"`
	CollationConnection     string `json:"collation_connection"`
	DatabaseCollation       string `json:"database_collation"`
}

type UserPrivilege struct {
	Grantee       string `json:"grantee"`
	TableCatalog  string `json:"table_catalog"`
	TableSchema   string `json:"table_schema"`
	TableName     string `json:"table_name"`
	PrivilegeType string `json:"privilege_type"`
	IsGrantable   string `json:"is_grantable"`
}

type Procedure struct {
	SpecificCatalog        string `json:"specific_catalog"`
	SpecificSchema         string `json:"specific_schema"`
	SpecificName           string `json:"specific_name"`
	RoutineCatalog         string `json:"routine_catalog"`
	RoutineSchema          string `json:"routine_schema"`
	RoutineName            string `json:"routine_name"`
	RoutineType            string `json:"routine_type"`
	DataAccess             string `json:"data_access"`
	IsDeterministic        string `json:"is_deterministic"`
	SQLDataAccess          string `json:"sql_data_access"`
	SQLPath                string `json:"sql_path"`
	SecurityType           string `json:"security_type"`
	ParameterStyle         string `json:"parameter_style"`
	SQLMode                string `json:"sql_mode"`
	Comment                string `json:"comment"`
	Definer                string `json:"definer"`
	CharacterSetClient     string `json:"character_set_client"`
	CollationConnection    string `json:"collation_connection"`
	DTDIdentifier          string `json:"dtd_identifier"`
	ExternalName           string `json:"external_name"`
	ExternalLanguage       string `json:"external_language"`
	SQLDataAccessRights    string `json:"sql_data_access_rights"`
	MaxDynamicResultSets   int    `json:"max_dynamic_result_sets"`
	Deterministic          string `json:"deterministic"`
	DatabaseCollation      string `json:"database_collation"`
	SQLSecurityInvoked     string `json:"sql_security_invoked"`
	SQLDataAccessInvoked   string `json:"sql_data_access_invoked"`
	SQLDataAccessExternal  string `json:"sql_data_access_external"`
	SQLDataAccessDynamic   string `json:"sql_data_access_dynamic"`
	SQLDataAccessTempTable string `json:"sql_data_access_temp_table"`
	SQLDataAccessMerge     string `json:"sql_data_access_merge"`
	SQLDataAccessReplTable string `json:"sql_data_access_repl_table"`
}
