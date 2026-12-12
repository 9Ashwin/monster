// Package log is the project's logging facade, implemented on top of the
// standard library's log/slog.
//
// Call sites keep the printf/structured split (Infof vs Infow) they already
// use; the implementation no longer depends on a third-party logging library.
package log

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime/debug"
	"sync"

	krtlog "github.com/go-kratos/kratos/v2/log"
	gormlogger "gorm.io/gorm/logger"
)

// Field is a structured log attribute.
type Field = slog.Attr

// Logger is the logging surface used across monster.
type Logger interface {
	Debugf(format string, args ...any)
	Debugw(msg string, keyvals ...any)
	Infof(format string, args ...any)
	Infow(msg string, keyvals ...any)
	Warnf(format string, args ...any)
	Warnw(msg string, keyvals ...any)
	Errorf(format string, args ...any)
	Errorw(err error, msg string, keyvals ...any)
	Panicf(format string, args ...any)
	Panicw(msg string, keyvals ...any)
	Fatalf(format string, args ...any)
	Fatalw(msg string, keyvals ...any)
	With(fields ...Field) Logger
	AddCallerSkip(skip int) Logger
	Sync()

	krtlog.Logger
	gormlogger.Interface
}

// slogLogger adapts *slog.Logger to the Logger interface.
type slogLogger struct {
	l    *slog.Logger
	opts *Options
}

var _ Logger = (*slogLogger)(nil)

var (
	mu  sync.Mutex
	std Logger = NewLogger(NewOptions())
)

// Init replaces the global logger.
func Init(opts *Options) {
	mu.Lock()
	defer mu.Unlock()
	std = NewLogger(opts)
}

// NewLogger builds a logger from opts.
func NewLogger(opts *Options) Logger {
	if opts == nil {
		opts = NewOptions()
	}

	handlerOpts := &slog.HandlerOptions{
		Level:     parseLevel(opts.Level),
		AddSource: !opts.DisableCaller,
	}

	var out io.Writer = os.Stdout
	if len(opts.OutputPaths) > 0 && opts.OutputPaths[0] != "stdout" {
		file, err := os.OpenFile(opts.OutputPaths[0], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "log: open %s: %v; falling back to stdout\n", opts.OutputPaths[0], err)
		} else {
			out = file
		}
	}

	var handler slog.Handler
	if opts.Format == "json" {
		handler = slog.NewJSONHandler(out, handlerOpts)
	} else {
		handler = slog.NewTextHandler(out, handlerOpts)
	}

	// Mask credentials, phone numbers and verification codes on every record.
	handler = redactHandler{Handler: handler}

	return &slogLogger{l: slog.New(handler), opts: opts}
}

// Default returns the global logger.
func Default() Logger { return std }

// Options returns the configuration this logger was built with.
func (l *slogLogger) Options() *Options { return l.opts }

// Sync is a no-op: slog writes through to the underlying writer synchronously.
func Sync() { std.Sync() }

func (l *slogLogger) Sync() {}

func Debugf(format string, args ...any) { std.Debugf(format, args...) }
func (l *slogLogger) Debugf(format string, args ...any) {
	l.l.Debug(fmt.Sprintf(format, args...))
}

func Debugw(msg string, keyvals ...any) { std.Debugw(msg, keyvals...) }
func (l *slogLogger) Debugw(msg string, keyvals ...any) {
	l.l.Debug(msg, keyvals...)
}

func Infof(format string, args ...any) { std.Infof(format, args...) }
func (l *slogLogger) Infof(format string, args ...any) {
	l.l.Info(fmt.Sprintf(format, args...))
}

func Infow(msg string, keyvals ...any) { std.Infow(msg, keyvals...) }
func (l *slogLogger) Infow(msg string, keyvals ...any) {
	l.l.Info(msg, keyvals...)
}

func Warnf(format string, args ...any) { std.Warnf(format, args...) }
func (l *slogLogger) Warnf(format string, args ...any) {
	l.l.Warn(fmt.Sprintf(format, args...))
}

func Warnw(msg string, keyvals ...any) { std.Warnw(msg, keyvals...) }
func (l *slogLogger) Warnw(msg string, keyvals ...any) {
	l.l.Warn(msg, keyvals...)
}

func Errorf(format string, args ...any) { std.Errorf(format, args...) }
func (l *slogLogger) Errorf(format string, args ...any) {
	l.l.Error(fmt.Sprintf(format, args...))
}

func Errorw(err error, msg string, keyvals ...any) { std.Errorw(err, msg, keyvals...) }
func (l *slogLogger) Errorw(err error, msg string, keyvals ...any) {
	l.l.Error(msg, append(keyvals, "err", err)...)
}

func Panicf(format string, args ...any) { std.Panicf(format, args...) }
func (l *slogLogger) Panicf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	l.l.Error(msg, "stack", string(debug.Stack()))
	panic(msg)
}

func Panicw(msg string, keyvals ...any) { std.Panicw(msg, keyvals...) }
func (l *slogLogger) Panicw(msg string, keyvals ...any) {
	l.l.Error(msg, append(keyvals, "stack", string(debug.Stack()))...)
	panic(msg)
}

func Fatalf(format string, args ...any) { std.Fatalf(format, args...) }
func (l *slogLogger) Fatalf(format string, args ...any) {
	l.l.Error(fmt.Sprintf(format, args...))
	os.Exit(1)
}

func Fatalw(msg string, keyvals ...any) { std.Fatalw(msg, keyvals...) }
func (l *slogLogger) Fatalw(msg string, keyvals ...any) {
	l.l.Error(msg, keyvals...)
	os.Exit(1)
}

func With(fields ...Field) Logger { return std.With(fields...) }

// With returns a child logger carrying the given attributes.
func (l *slogLogger) With(fields ...Field) Logger {
	args := make([]any, 0, len(fields))
	for _, f := range fields {
		args = append(args, f)
	}
	return &slogLogger{l: l.l.With(args...), opts: l.opts}
}

func AddCallerSkip(skip int) Logger { return std.AddCallerSkip(skip) }

// AddCallerSkip is retained for API compatibility; log/slog resolves the
// caller itself and offers no skip option.
func (l *slogLogger) AddCallerSkip(int) Logger { return l }

func formatMessage(msg string, args ...any) string {
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

// parseLevel maps the project's level names onto slog levels.
func parseLevel(level string) slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(level)); err == nil {
		return l
	}
	switch level {
	case "dpanic", "panic", "fatal":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
