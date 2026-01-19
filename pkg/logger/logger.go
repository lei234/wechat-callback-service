package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	defaultLogger *slog.Logger
	logLevel      = new(slog.LevelVar)
)

// Init 初始化日志系统
func Init(level, filePath string, maxSize, maxBackups, maxAge int, compress bool) error {
	// 设置日志级别
	if err := setLogLevel(level); err != nil {
		return err
	}

	// 创建日志目录
	if filePath != "" {
		dir := filepath.Dir(filePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// 配置日志输出
	var writers []io.Writer

	// 控制台输出
	writers = append(writers, os.Stdout)

	// 文件输出
	if filePath != "" {
		fileWriter := &lumberjack.Logger{
			Filename:   filePath,
			MaxSize:    maxSize,    // MB
			MaxBackups: maxBackups,
			MaxAge:     maxAge,     // 天
			Compress:   compress,
			LocalTime:  true,
		}
		writers = append(writers, fileWriter)
	}

	// 创建多写入器
	multiWriter := io.MultiWriter(writers...)

	// 创建logger
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	handler := slog.NewTextHandler(multiWriter, opts)
	defaultLogger = slog.New(handler)

	return nil
}

// setLogLevel 设置日志级别
func setLogLevel(level string) error {
	switch level {
	case "debug":
		logLevel.Set(slog.LevelDebug)
	case "info":
		logLevel.Set(slog.LevelInfo)
	case "warn":
		logLevel.Set(slog.LevelWarn)
	case "error":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}
	return nil
}

// GetLogger 获取默认logger
func GetLogger() *slog.Logger {
	if defaultLogger == nil {
		// 如果未初始化，使用默认logger
		defaultLogger = slog.Default()
	}
	return defaultLogger
}

// With 添加字段
func With(args ...any) *slog.Logger {
	return GetLogger().With(args...)
}

// Debug 日志级别：Debug
func Debug(msg string, args ...any) {
	GetLogger().Debug(msg, args...)
}

// Info 日志级别：Info
func Info(msg string, args ...any) {
	GetLogger().Info(msg, args...)
}

// Warn 日志级别：Warn
func Warn(msg string, args ...any) {
	GetLogger().Warn(msg, args...)
}

// Error 日志级别：Error
func Error(msg string, args ...any) {
	GetLogger().Error(msg, args...)
}

// WithRequestID 添加请求ID
func WithRequestID(requestID string) *slog.Logger {
	return With("request_id", requestID)
}

// LogCallback 记录回调日志
func LogCallback(requestID, eventType string, args ...any) {
	WithRequestID(requestID).Info("callback received", append([]any{"event_type", eventType}, args...)...)
}

// LogCallbackSuccess 记录回调处理成功
func LogCallbackSuccess(requestID, eventType string, args ...any) {
	WithRequestID(requestID).Info("callback processed successfully", append([]any{"event_type", eventType}, args...)...)
}

// LogCallbackError 记录回调处理失败
func LogCallbackError(requestID, eventType string, err error, args ...any) {
	WithRequestID(requestID).Error("callback processing failed", append([]any{"event_type", eventType, "error", err.Error()}, args...)...)
}
