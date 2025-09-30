package loggerx

import (
	"fmt"
	"go-template/pkg/configx"
	"go-template/pkg/utils"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger 封装 zap.Logger，提供更便捷的使用方式
type Logger struct {
	*zap.Logger
	config *configx.LoggerConfig
}

// NewLogger 创建新的日志器
func NewLogger(cfg *configx.LoggerConfig) (*Logger, error) {
	if cfg == nil {
		return nil, fmt.Errorf("logger config cannot be nil")
	}

	// 验证配置
	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("invalid logger config: %w", err)
	}

	// 创建日志目录
	logDir, err := createLogDir(cfg.FilePath)
	if err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	// 生成 WriteSyncer
	writeSyncer, err := createWriteSyncer(cfg, logDir)
	if err != nil {
		return nil, fmt.Errorf("create write syncer: %w", err)
	}

	// 创建 zap core
	core := zapcore.NewCore(
		createEncoder(cfg),
		writeSyncer,
		parseLevel(cfg.Level),
	)

	// 创建 logger 选项
	options := createOptions(cfg)

	zapLogger := zap.New(core, options...)

	return &Logger{
		Logger: zapLogger,
		config: cfg,
	}, nil
}

// validateConfig 验证配置参数
func validateConfig(cfg *configx.LoggerConfig) error {
	if cfg.FilePath == "" {
		return fmt.Errorf("file path cannot be empty")
	}
	if cfg.FileName == "" {
		return fmt.Errorf("file name cannot be empty")
	}
	if cfg.MaxSize <= 0 {
		return fmt.Errorf("max size must be positive")
	}
	if cfg.MaxBackups < 0 {
		return fmt.Errorf("max backups cannot be negative")
	}
	if cfg.MaxAge < 0 {
		return fmt.Errorf("max age cannot be negative")
	}
	return nil
}

// createLogDir 创建日志目录
func createLogDir(relativePath string) (string, error) {
	rootDir, err := utils.GetProjectRoot()
	if err != nil {
		return "", fmt.Errorf("get project root: %w", err)
	}

	logDir := filepath.Join(rootDir, relativePath)

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return "", fmt.Errorf("create directory %s: %w", logDir, err)
	}

	return logDir, nil
}

// createWriteSyncer 创建写入同步器
func createWriteSyncer(cfg *configx.LoggerConfig, logDir string) (zapcore.WriteSyncer, error) {
	logFilePath := filepath.Join(logDir, cfg.FileName)

	lumberJack := &lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    cfg.MaxSize, // MB
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,   // days
		Compress:   cfg.Compress, // 压缩旧日志文件
		LocalTime:  true,         // 使用本地时间
	}

	var writers []zapcore.WriteSyncer
	writers = append(writers, zapcore.AddSync(lumberJack))

	// 根据配置决定是否同时输出到控制台
	if cfg.EnableConsole {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}

	if len(writers) == 1 {
		return writers[0], nil
	}

	return zapcore.NewMultiWriteSyncer(writers...), nil
}

// createEncoder 创建编码器
func createEncoder(cfg *configx.LoggerConfig) zapcore.Encoder {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     customTimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 根据配置选择编码格式
	if cfg.Format == "json" {
		// 对于 JSON 格式，我们创建一个包装的编码器来处理堆栈跟踪
		baseEncoder := zapcore.NewJSONEncoder(encoderConfig)
		return &customJSONEncoder{Encoder: baseEncoder}
	}
	return zapcore.NewConsoleEncoder(encoderConfig)
}

// customTimeEncoder 自定义时间编码器
func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
}

// customJSONEncoder 自定义 JSON 编码器，用于优化堆栈跟踪格式
type customJSONEncoder struct {
	zapcore.Encoder
}

// EncodeEntry 重写编码入口方法，自定义堆栈跟踪格式
func (enc *customJSONEncoder) EncodeEntry(ent zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	// 处理 Entry 中的堆栈跟踪
	if ent.Stack != "" {
		cleanedStack := cleanStacktrace(ent.Stack)
		// 将清理后的堆栈添加到字段中
		fields = append(fields, zap.Any("stacktrace", cleanedStack))
		// 清空原始堆栈以避免重复
		ent.Stack = ""
	}

	// 处理字段中的堆栈跟踪
	for i, field := range fields {
		if field.Key == "stacktrace" && field.Type == zapcore.StringType {
			// 将堆栈跟踪转换为清理后的数组格式
			cleanedStack := cleanStacktrace(field.String)
			fields[i] = zap.Any("stacktrace", cleanedStack)
		}
	}

	return enc.Encoder.EncodeEntry(ent, fields)
}

// cleanStacktrace 清理堆栈跟踪，移除运行时信息并转换为数组
func cleanStacktrace(stacktrace string) []string {
	if stacktrace == "" {
		return nil
	}

	lines := strings.Split(stacktrace, "\n")
	var cleanedLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 过滤掉 Go 运行时的内部调用
		if strings.Contains(line, "runtime.") ||
			strings.Contains(line, "go/src/runtime/") ||
			strings.Contains(line, "testing.") {
			continue
		}

		cleanedLines = append(cleanedLines, line)
	}

	return cleanedLines
}

// parseLevel 解析日志级别
func parseLevel(levelStr string) zapcore.Level {
	level, err := zapcore.ParseLevel(levelStr)
	if err != nil {
		return zapcore.InfoLevel // 默认级别
	}
	return level
}

// createOptions 创建 logger 选项
func createOptions(cfg *configx.LoggerConfig) []zap.Option {
	var options []zap.Option

	// 添加调用者信息
	if cfg.EnableCaller {
		// 首先启用 caller 功能
		options = append(options, zap.AddCaller())
		// 然后跳过我们的封装层：global.go 的 Info() 和 logger.go 的 Info()
		options = append(options, zap.AddCallerSkip(2))
	}

	// 添加堆栈跟踪（仅在 Fatal 级别触发，避免过多噪音）
	if cfg.EnableStacktrace {
		options = append(options, zap.AddStacktrace(zapcore.FatalLevel))
	}

	// 开发模式
	if cfg.Development {
		options = append(options, zap.Development())
	}

	return options
}

// 便捷方法

func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.Logger.Debug(msg, fields...)
}

func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.Logger.Info(msg, fields...)
}

func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.Logger.Warn(msg, fields...)
}

func (l *Logger) Error(msg string, fields ...zap.Field) {
	l.Logger.Error(msg, fields...)
}

func (l *Logger) Fatal(msg string, fields ...zap.Field) {
	l.Logger.Fatal(msg, fields...)
}

// 带格式化的便捷方法

func (l *Logger) Debugf(format string, args ...interface{}) {
	l.Logger.Debug(fmt.Sprintf(format, args...))
}

func (l *Logger) Infof(format string, args ...interface{}) {
	l.Logger.Info(fmt.Sprintf(format, args...))
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	l.Logger.Warn(fmt.Sprintf(format, args...))
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	l.Logger.Error(fmt.Sprintf(format, args...))
}

func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.Logger.Fatal(fmt.Sprintf(format, args...))
}

// WithField 添加单个字段
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		Logger: l.Logger.With(zap.Any(key, value)),
		config: l.config,
	}
}

// WithFields 添加多个字段
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	var zapFields []zap.Field
	for k, v := range fields {
		zapFields = append(zapFields, zap.Any(k, v))
	}
	return &Logger{
		Logger: l.Logger.With(zapFields...),
		config: l.config,
	}
}

// WithZapFields 添加 zap 字段
func (l *Logger) WithZapFields(fields ...zap.Field) *Logger {
	return &Logger{
		Logger: l.Logger.With(fields...),
		config: l.config,
	}
}

// Sync 同步日志
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// GetLevel 获取当前日志级别
func (l *Logger) GetLevel() zapcore.Level {
	return parseLevel(l.config.Level)
}

// SetLevel 动态设置日志级别（需要使用 AtomicLevel）
// 注意：这个实现比较简单，生产环境中建议使用 AtomicLevel
func (l *Logger) IsDebugEnabled() bool {
	return l.GetLevel() <= zapcore.DebugLevel
}

// Close 关闭日志器
func (l *Logger) Close() error {
	return l.Sync()
}
