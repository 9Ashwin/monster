package log

import (
	"context"
	"log/slog"

	krtlog "github.com/go-kratos/kratos/v2/log"
)

// Log implements the kratos logger interface on top of slog.
func (l *slogLogger) Log(level krtlog.Level, keyvals ...any) error {
	if len(keyvals)%2 != 0 {
		l.l.Warn("kratos log: keyvals must appear in pairs", "keyvals", keyvals)
		return nil
	}

	var slogLevel slog.Level
	switch level {
	case krtlog.LevelDebug:
		slogLevel = slog.LevelDebug
	case krtlog.LevelInfo:
		slogLevel = slog.LevelInfo
	case krtlog.LevelWarn:
		slogLevel = slog.LevelWarn
	case krtlog.LevelError, krtlog.LevelFatal:
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	l.l.Log(context.Background(), slogLevel, "", keyvals...)
	return nil
}
