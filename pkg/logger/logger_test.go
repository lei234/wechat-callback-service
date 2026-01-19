package logger

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInit(t *testing.T) {
	// 创建临时日志目录
	tempDir := filepath.Join(os.TempDir(), "logs-test")
	logFile := filepath.Join(tempDir, "test.log")

	// 初始化日志
	err := Init("debug", logFile, 1, 1, 1, false)
	if err != nil {
		t.Fatalf("Failed to init logger: %v", err)
	}

	// 测试日志输出
	Debug("This is a debug message", "key", "value")
	Info("This is an info message", "key", "value")
	Warn("This is a warn message", "key", "value")
	Error("This is an error message", "key", "value")

	// 等待文件写入
	time.Sleep(100 * time.Millisecond)

	// 检查日志文件是否存在
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Errorf("Log file was not created")
	}

	// 清理
	os.RemoveAll(tempDir)
}

func TestWithRequestID(t *testing.T) {
	err := Init("info", "", 0, 0, 0, false)
	if err != nil {
		t.Fatalf("Failed to init logger: %v", err)
	}

	requestID := "test-request-123"
	logger := WithRequestID(requestID)
	logger.Info("Test message with request ID")

	if logger == nil {
		t.Error("Logger should not be nil")
	}
}

func TestLogCallback(t *testing.T) {
	Init("debug", "", 0, 0, 0, false)

	requestID := "req-001"
	eventType := "user_create"

	LogCallback(requestID, eventType, "userid", "zhangsan")
	LogCallbackSuccess(requestID, eventType, "userid", "zhangsan")
	LogCallbackError(requestID, eventType, nil, "userid", "zhangsan")
}
