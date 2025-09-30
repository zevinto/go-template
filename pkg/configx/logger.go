package configx

// LoggerConfig 日志配置
type LoggerConfig struct {
	// 基础配置
	Level  string `mapstructure:"level" validate:"required,oneof=debug info warn error fatal"`
	Format string `mapstructure:"format" validate:"required,oneof=json console"`

	// 文件配置
	FilePath string `mapstructure:"file_path" validate:"required"`
	FileName string `mapstructure:"file_name" validate:"required"`

	// 轮转配置
	MaxSize    int  `mapstructure:"max_size" validate:"required,min=1"`
	MaxAge     int  `mapstructure:"max_age" validate:"min=0"`
	MaxBackups int  `mapstructure:"max_backups" validate:"min=0"`
	Compress   bool `mapstructure:"compress"`

	// 功能开关
	EnableConsole    bool `mapstructure:"enable_console"`
	EnableCaller     bool `mapstructure:"enable_caller"`
	EnableStacktrace bool `mapstructure:"enable_stacktrace"`
	Development      bool `mapstructure:"development"`
}
