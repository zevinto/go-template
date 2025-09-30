package configx

import (
	"fmt"
	"time"
)

// ServerConfig 服务器配置
type ServerConfig struct {
	Name         string        `mapstructure:"name" validate:"required"`
	Port         int           `mapstructure:"port" validate:"required,min=1,max=65535"`
	Env          string        `mapstructure:"env" validate:"required,oneof=development test production"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout" default:"30s"`
	WriteTimeout time.Duration `mapstructure:"write_timeout" default:"30s"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout" default:"60s"`
}

// IsDevelopment 检查是否为开发环境
func (s *ServerConfig) IsDevelopment() bool {
	return s.Env == "development"
}

// IsProduction 检查是否为生产环境
func (s *ServerConfig) IsProduction() bool {
	return s.Env == "production"
}

// GetAddress 获取服务器地址
func (s *ServerConfig) GetAddress() string {
	return fmt.Sprintf(":%d", s.Port)
}
