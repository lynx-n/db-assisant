package models

type ServerConfig struct {
	Name     string `mapstructure:"name"`
	Port     string `mapstructure:"port"`
	LogLevel string `mapstructure:"loglevel"`
	Env      string `mapstructure:"env"`
}

type DBConfig struct {
	Driver      string `json:"driver" yaml:"driver"`           // 数据库驱动类型（mysql, postgres等）
	Host        string `json:"host" yaml:"host"`               // 数据库主机地址
	Port        int    `json:"port" yaml:"port"`               // 数据库端口
	Username    string `json:"username" yaml:"username"`       // 数据库用户名
	Password    string `json:"password" yaml:"password"`       // 数据库密码
	SchemaName  string `json:"schema" yaml:"schemaName"`       // 数据库名
	MaxIdleCon  int    `json:"maxIdleCon" yaml:"maxIdleCon"`   // 最大空闲连接数
	MaxOpenCon  int    `json:"maxOpenCon" yaml:"maxOpenCon"`   // 最大打开连接数
	TablePrefix string `json:"tablePrefix" yaml:"tablePrefix"` // 表前缀
	LogLevel    string `json:"logLevel" yaml:"logLevel"`       // 日志级别
}

type Config struct {
	ServerConfig ServerConfig `mapstructure:"server"`
	DBConfig     DBConfig     `mapstructure:"database"`
}
