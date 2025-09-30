package config

import (
	"fmt"
	"go-template/pkg/configx"
	"go-template/pkg/utils"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server   configx.ServerConfig   `mapstructure:"server"`
	Database configx.DatabaseConfig `mapstructure:"database"`
	Logger   configx.LoggerConfig   `mapstructure:"logger"`
	Redis    configx.RedisConfig    `mapstructure:"redis"`
	JWT      configx.JWTConfig      `mapstructure:"jwt"`
}

var (
	config     *Config
	configOnce sync.Once
	configErr  error // 用于存储加载配置时的错误

	// 支持的环境
	ValidEnvironments = []string{"development", "test", "production"}
	DefaultEnv        = "development"
)

// GetConfig 获取配置实例（单例模式）
// 首次调用时会加载配置，后续调用将返回缓存的实例。
// 如果加载失败，将返回错误。
func GetConfig() (*Config, error) {
	configOnce.Do(func() {
		config, configErr = loadConfigWithAutoDetect()
	})
	return config, configErr
}

// LoadConfig 从指定路径加载配置（非单例模式）
// 用于 CLI 应用中需要指定配置文件路径的场景
func LoadConfig(configPath string) (*Config, error) {
	return loadConfigFromFile(configPath)
}

// loadConfigWithAutoDetect 自动检测并加载配置文件
func loadConfigWithAutoDetect() (*Config, error) {
	env := getEnvironment()
	configPath, err := findConfigFile(env)
	if err != nil {
		return nil, fmt.Errorf("find config file failed: %w", err)
	}
	return loadConfigFromFile(configPath)
}

// loadConfigFromFile 从指定文件加载配置（统一的配置加载逻辑）
func loadConfigFromFile(configPath string) (*Config, error) {
	// 创建并配置 viper 实例
	v := createViperInstance()
	v.SetConfigFile(configPath)

	// 读取配置文件
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file '%s' failed: %w", configPath, err)
	}

	// 解析并验证配置
	return parseAndValidateConfig(v)
}

// createViperInstance 创建并配置 viper 实例
func createViperInstance() *viper.Viper {
	v := viper.New()
	v.SetConfigType("yaml")

	// 支持环境变量覆盖
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetEnvPrefix("APP")

	return v
}

// parseAndValidateConfig 解析并验证配置
func parseAndValidateConfig(v *viper.Viper) (*Config, error) {
	var cfg Config

	// 使用自定义解码钩子解析配置
	if err := v.Unmarshal(&cfg, viper.DecodeHook(
		mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.TextUnmarshallerHookFunc(),
			DefaultValueHookFunc(),
		),
	)); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	// 验证配置
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("validate config failed: %w", err)
	}

	return &cfg, nil
}

// findConfigFile 查找配置文件
func findConfigFile(env string) (string, error) {
	rootDir, err := utils.GetProjectRoot()
	if err != nil {
		return "", fmt.Errorf("get project root: %w", err)
	}

	configDir := filepath.Join(rootDir, "config")

	// 按优先级尝试多个配置文件路径
	configFiles := []string{
		filepath.Join(configDir, fmt.Sprintf("config.%s.yaml", env)),
		filepath.Join(configDir, fmt.Sprintf("config.%s.yml", env)),
		filepath.Join(configDir, "config.yaml"),
		filepath.Join(configDir, "config.yml"),
	}

	for _, file := range configFiles {
		if utils.FileExists(file) {
			return file, nil
		}
	}

	return "", fmt.Errorf("no config file found in %s for environment %s", configDir, env)
}

// getEnvironment 获取运行环境
func getEnvironment() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = os.Getenv("GO_ENV")
	}
	if env == "" {
		env = DefaultEnv
	}

	// 验证环境是否有效
	for _, validEnv := range ValidEnvironments {
		if env == validEnv {
			return env
		}
	}

	fmt.Printf("Warning: invalid environment '%s', using default '%s'\n", env, DefaultEnv)
	return DefaultEnv
}

// DefaultValueHookFunc 是一个 mapstructure 的解码钩子，用于处理 'default' 标签。
// 当字段值为其类型的零值时，它会使用 'default' 标签中的值填充。
func DefaultValueHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data interface{}) (interface{}, error) {
		// 如果数据不是 map[string]interface{}，则不处理
		val, ok := data.(map[string]interface{})
		if !ok {
			return data, nil
		}

		// 遍历结构体的所有字段
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			// 获取 mapstructure 标签名
			tag := field.Tag.Get("mapstructure")
			if tag == "" {
				tag = strings.ToLower(field.Name)
			}

			// 如果 map 中不存在该字段，则检查 'default' 标签
			if _, ok := val[tag]; !ok {
				defaultValue := field.Tag.Get("default")
				if defaultValue != "" {
					val[tag] = defaultValue
				}
			}
		}
		return val, nil
	}
}

// validateConfig 使用 validator 库递归验证整个配置结构体
func validateConfig(cfg *Config) error {
	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		// 提供更友好的验证错误信息
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			var errorMessages []string
			for _, validationError := range validationErrors {
				errorMessages = append(errorMessages, fmt.Sprintf(
					"field '%s' failed validation: %s",
					validationError.Field(),
					validationError.Tag(),
				))
			}
			return fmt.Errorf("config validation failed: %s", strings.Join(errorMessages, "; "))
		}
		return fmt.Errorf("config validation failed: %w", err)
	}
	return nil
}
