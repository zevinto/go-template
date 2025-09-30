package loggerx

import (
	"go-template/pkg/configx"
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger   *Logger
	once           sync.Once
	fallbackLogger *Logger
)

func init() {
	// 创建一个最小化的备用日志记录器，用于在全局日志记录器初始化失败或未初始化时提供日志输出
	encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	core := zapcore.NewCore(encoder, zapcore.AddSync(os.Stderr), zap.ErrorLevel)
	fallbackLogger = &Logger{Logger: zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.PanicLevel))}
}

// Init 初始化全局日志器
func Init(cfg *configx.LoggerConfig) error {
	var err error
	once.Do(func() {
		var logger *Logger
		logger, err = NewLogger(cfg)
		if err == nil {
			globalLogger = logger
		}
	})
	return err
}

// GetGlobalLogger 安全地获取全局日志记录器实例。
// 如果全局日志记录器未初始化，它将返回一个备用日志记录器并记录一条警告。
func GetGlobalLogger() *Logger {
	if globalLogger == nil {
		fallbackLogger.Warn("Warning: Global logger is not initialized. Using fallback logger.")
		return fallbackLogger
	}
	return globalLogger
}

// 全局便捷方法

func Debug(msg string, fields ...zap.Field) {
	GetGlobalLogger().Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	GetGlobalLogger().Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	GetGlobalLogger().Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	GetGlobalLogger().Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	GetGlobalLogger().Fatal(msg, fields...)
}

// 全局格式化方法

func Debugf(format string, args ...interface{}) {
	GetGlobalLogger().Debugf(format, args...)
}

func Infof(format string, args ...interface{}) {
	GetGlobalLogger().Infof(format, args...)
}

func Warnf(format string, args ...interface{}) {
	GetGlobalLogger().Warnf(format, args...)
}

func Errorf(format string, args ...interface{}) {
	GetGlobalLogger().Errorf(format, args...)
}

func Fatalf(format string, args ...interface{}) {
	GetGlobalLogger().Fatalf(format, args...)
}

// WithField 全局带字段方法
func WithField(key string, value interface{}) *Logger {
	return GetGlobalLogger().WithField(key, value)
}

func WithFields(fields map[string]interface{}) *Logger {
	return GetGlobalLogger().WithFields(fields)
}

// Sync 同步全局日志器
func Sync() error {
	if globalLogger != nil {
		return globalLogger.Sync()
	}
	return nil
}
