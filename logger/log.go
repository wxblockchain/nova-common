package logger

import "context"

type Fields map[string]interface{}

type Field struct {
	Key   string
	Value any
}

// Logger 日志接口。
// Fatal 方法会调用 os.Exit(1)，Panic 方法会触发 panic，使用时请注意。
type Logger interface {
	Trace(msg string, fields ...Field)
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	// Fatal 打印日志后调用 os.Exit(1)。
	Fatal(msg string, fields ...Field)
	// Panic 打印日志后触发 panic。
	Panic(msg string, fields ...Field)

	Tracef(format string, args ...any)
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
	// Fatalf 打印日志后调用 os.Exit(1)。
	Fatalf(format string, args ...any)
	// Panicf 打印日志后触发 panic。
	Panicf(format string, args ...any)

	WithFields(fields ...Field) Logger
	// WithError 返回一个附加了 error 字段的新 Logger 实例。
	WithError(err error) Logger
	// WithContext 返回一个新的 Logger 实例。
	// 当前实现不会自动从 context 中提取字段，仅将 context 传递给底层日志框架。
	// 如需从 context 传递字段，请使用 WithFields 显式添加。
	WithContext(ctx context.Context) Logger

	Sync() error
	Close() error
}
