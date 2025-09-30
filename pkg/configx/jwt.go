package configx

import "time"

// JWTConfig 配置
type JWTConfig struct {
	Secret        string        `mapstructure:"secret" validate:"required"` // TODO: In production, add 'min=32' back for security
	Issuer        string        `mapstructure:"issuer" validate:"required"`
	AccessTTL     time.Duration `mapstructure:"access_ttl" validate:"required"`
	RefreshTTL    time.Duration `mapstructure:"refresh_ttl" validate:"required"`
	SigningMethod string        `mapstructure:"signing_method" validate:"oneof=HS256 HS384 HS512" default:"HS256"`
}
