package model

// 系统配置
type SysConfig struct {
	ID             string `gorm:"column:id" json:"id"`
	ConfigCode     string `gorm:"column:config_code" json:"config_code"`
	ConfigName     string `gorm:"column:config_name" json:"config_name"`
	ConfigValue    string `gorm:"column:config_value" json:"config_value"`
	ConfigDesc     string `gorm:"column:config_desc" json:"config_desc"`
	PreConfigValue string `gorm:"column:pre_config_value" json:"pre_config_value"`
	IsDeleted      int    `gorm:"column:is_deleted" json:"is_deleted"`
	CreateTime     string `gorm:"column:create_time" json:"create_time"`
	UpdateTime     string `gorm:"column:update_time" json:"update_time"`
	Operator       string `gorm:"column:operator" json:"operator"`
	ConfigModel    string `gorm:"column:config_model" json:"config_model"`
}
