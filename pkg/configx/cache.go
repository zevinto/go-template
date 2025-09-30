package configx

import "time"

// RedisConfig 缓存配置
type RedisConfig struct {
	Host         string        `mapstructure:"host" validate:"required"`
	Port         int           `mapstructure:"port" validate:"required,min=1,max=65535"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db" validate:"min=0,max=15"`
	PoolSize     int           `mapstructure:"pool_size" default:"10"`
	MinIdleConns int           `mapstructure:"min_idle_conns" default:"2"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout" default:"5m"`
}
