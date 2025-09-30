package common

import (
	"fmt"
	"go-template/internal/config"
	"go-template/pkg/loggerx"
	"os"

	"github.com/urfave/cli/v3"
	"go.uber.org/zap"
)

// InitializeLogger 初始化日志记录器
func InitializeLogger(cfg *config.Config, verbose bool) error {
	// 如果启用了 verbose 模式，临时调整日志级别
	if verbose {
		cfg.Logger.Level = "debug"
		cfg.Logger.Development = true
	}

	if err := loggerx.Init(&cfg.Logger); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	return nil
}

// LoadConfigFromCommand 从命令行参数加载配置
func LoadConfigFromCommand(cmd *cli.Command) (*config.Config, error) {
	configPath := cmd.String("config")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config from %s: %w", configPath, err)
	}

	return cfg, nil
}

// HandleError 统一的错误处理
func HandleError(err error, message string) {
	if err != nil {
		if loggerx.GetGlobalLogger() != nil {
			loggerx.Error(message, zap.Error(err))
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s: %v\n", message, err)
		}
		os.Exit(1)
	}
}

// LogInfo 记录信息日志
func LogInfo(message string, fields ...zap.Field) {
	if loggerx.GetGlobalLogger() != nil {
		loggerx.Info(message, fields...)
	} else {
		fmt.Printf("Info: %s\n", message)
	}
}

// LogError 记录错误日志
func LogError(message string, err error) {
	if loggerx.GetGlobalLogger() != nil {
		loggerx.Error(message, zap.Error(err))
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s: %v\n", message, err)
	}
}

// LogWarn 记录警告日志
func LogWarn(message string, fields ...zap.Field) {
	if loggerx.GetGlobalLogger() != nil {
		loggerx.Warn(message, fields...)
	} else {
		fmt.Printf("Warning: %s\n", message)
	}
}

// SetupCommand 为命令设置通用的前置处理
func SetupCommand(cmd *cli.Command) (*config.Config, error) {
	// 加载配置
	cfg, err := LoadConfigFromCommand(cmd)
	if err != nil {
		return nil, err
	}

	// 初始化日志
	verbose := cmd.Bool("verbose")
	if err := InitializeLogger(cfg, verbose); err != nil {
		return nil, err
	}

	return cfg, nil
}

// PrintSuccess 打印成功消息
func PrintSuccess(message string) {
	fmt.Printf("✅ %s\n", message)
}

// PrintError 打印错误消息
func PrintError(message string) {
	fmt.Printf("❌ %s\n", message)
}

// PrintWarning 打印警告消息
func PrintWarning(message string) {
	fmt.Printf("⚠️  %s\n", message)
}

// PrintInfo 打印信息消息
func PrintInfo(message string) {
	fmt.Printf("ℹ️  %s\n", message)
}
