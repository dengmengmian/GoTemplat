// Package logger provides a unified structured logging interface and context field propagation.
package logger

// 本文件实现统一业务日志入口和上下文字段透传能力。

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"gotribe/internal/config"
)

// contextKey 用于在上下文中存放日志字段的键类型。
type contextKey string

const (
	contextKeyRequestID contextKey = "request_id"
	contextKeyProjectID contextKey = "project_id"
	contextKeyUserID    contextKey = "user_id"
	contextKeyUsername  contextKey = "username"
	contextKeyTraceID   contextKey = "trace_id"
	contextKeySpanID    contextKey = "span_id"
)

var defaultLogger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))

// Init 按运行环境初始化全局日志器。
func Init(app config.AppConfig) {
	handlerOptions := &slog.HandlerOptions{
		Level: levelForEnv(app),
	}

	if app.IsProduction() {
		defaultLogger = slog.New(slog.NewJSONHandler(os.Stdout, handlerOptions))
		return
	}

	defaultLogger = slog.New(slog.NewTextHandler(os.Stdout, handlerOptions))
}

// Debug 输出调试级别日志。
func Debug(ctx context.Context, msg string, args ...any) {
	defaultLogger.DebugContext(ctx, msg, append(contextArgs(ctx), args...)...)
}

// Info 输出信息级别日志。
func Info(ctx context.Context, msg string, args ...any) {
	defaultLogger.InfoContext(ctx, msg, append(contextArgs(ctx), args...)...)
}

// Warn 输出警告级别日志。
func Warn(ctx context.Context, msg string, args ...any) {
	defaultLogger.WarnContext(ctx, msg, append(contextArgs(ctx), args...)...)
}

// Error 输出错误级别日志。
func Error(ctx context.Context, msg string, args ...any) {
	defaultLogger.ErrorContext(ctx, msg, append(contextArgs(ctx), args...)...)
}

// WithRequestID 向上下文写入请求 ID。
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return withString(ctx, contextKeyRequestID, requestID)
}

// WithProjectID 向上下文写入项目 ID。
func WithProjectID(ctx context.Context, projectID string) context.Context {
	return withString(ctx, contextKeyProjectID, projectID)
}

// WithUsername 向上下文写入用户名。
func WithUsername(ctx context.Context, username string) context.Context {
	return withString(ctx, contextKeyUsername, username)
}

// WithUserID 向上下文写入用户 ID。
func WithUserID(ctx context.Context, userID int64) context.Context {
	if userID <= 0 {
		return ctx
	}
	return context.WithValue(ctx, contextKeyUserID, userID)
}

// WithTrace 向上下文写入 trace_id 与 span_id。
func WithTrace(ctx context.Context, traceID, spanID string) context.Context {
	ctx = withString(ctx, contextKeyTraceID, traceID)
	return withString(ctx, contextKeySpanID, spanID)
}

// withString 向上下文写入字符串类型日志字段。
func withString(ctx context.Context, key contextKey, value string) context.Context {
	value = strings.TrimSpace(value)
	if value == "" {
		return ctx
	}
	return context.WithValue(ctx, key, value)
}

// levelForEnv 根据运行环境选择默认日志级别。
func levelForEnv(app config.AppConfig) slog.Level {
	switch {
	case app.IsDevelopment():
		return slog.LevelDebug
	case app.IsProduction():
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// contextArgs 从上下文中提取需要写入日志的字段。
func contextArgs(ctx context.Context) []any {
	if ctx == nil {
		return nil
	}

	args := make([]any, 0, 8)
	if requestID, ok := ctx.Value(contextKeyRequestID).(string); ok && requestID != "" {
		args = append(args, "request_id", requestID)
	}
	if projectID, ok := ctx.Value(contextKeyProjectID).(string); ok && projectID != "" {
		args = append(args, "project_id", projectID)
	}
	if userID, ok := ctx.Value(contextKeyUserID).(int64); ok && userID > 0 {
		args = append(args, "user_id", userID)
	}
	if username, ok := ctx.Value(contextKeyUsername).(string); ok && username != "" {
		args = append(args, "username", username)
	}
	if traceID, ok := ctx.Value(contextKeyTraceID).(string); ok && traceID != "" {
		args = append(args, "trace_id", traceID)
	}
	if spanID, ok := ctx.Value(contextKeySpanID).(string); ok && spanID != "" {
		args = append(args, "span_id", spanID)
	}
	return args
}
