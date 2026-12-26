// Package logger 提供统一的 JSON 运行日志输出。
// 运行日志只写 stdout，由 Loki/CLS/ELK 采集，不进入 MySQL 审计表。
package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// Init 初始化 slog 全局 logger，并返回 service logger。
func Init(service string) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	logger := slog.New(handler).With("service", service)
	slog.SetDefault(logger)
	return logger
}

// Warn 输出一条通用警告日志。
func Warn(args ...any) {
	slog.Warn(fmt.Sprint(args...))
}

// Warnf 输出格式化警告日志。
func Warnf(format string, args ...any) {
	slog.Warn(fmt.Sprintf(format, args...))
}

// Errorf 输出格式化错误日志。
func Errorf(format string, args ...any) {
	slog.Error(fmt.Sprintf(format, args...))
}
