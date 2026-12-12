package log

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
)

const loggerKeyForGin = "MonsterLogger"

// contextKey is how we find Loggers in a context.Context.
type contextKey struct{}

// WithContext returns a copy of ctx carrying a logger with the given keyvals.
func WithContext(ctx context.Context, keyvals ...any) context.Context {
	return withLogger(ctx, FromContext(ctx).With(fieldsFrom(keyvals)...))
}

func withLogger(ctx context.Context, l Logger) context.Context {
	// *gin.Context has its own key-value store and does not implement
	// context.WithValue semantics for custom keys.
	if c, ok := ctx.(*gin.Context); ok {
		c.Set(loggerKeyForGin, l)
		return c
	}
	return context.WithValue(ctx, contextKey{}, l)
}

// FromContext returns the logger stored in ctx, or the global logger.
func FromContext(ctx context.Context, keyvals ...any) Logger {
	var key any = contextKey{}
	if _, ok := ctx.(*gin.Context); ok {
		key = loggerKeyForGin
	}

	l := std
	if ctx != nil {
		if stored, ok := ctx.Value(key).(Logger); ok {
			l = stored
		}
	}

	if len(keyvals) >= 2 {
		l = l.With(fieldsFrom(keyvals)...)
	}
	return l
}

// C returns the logger associated with ctx.
func C(ctx context.Context) Logger {
	return FromContext(ctx)
}

// fieldsFrom converts alternating key/value arguments into slog attributes.
func fieldsFrom(keyvals []any) []Field {
	fields := make([]Field, 0, len(keyvals)/2)
	for i := 0; i+1 < len(keyvals); i += 2 {
		fields = append(fields, slog.Any(fmt.Sprint(keyvals[i]), keyvals[i+1]))
	}
	return fields
}
