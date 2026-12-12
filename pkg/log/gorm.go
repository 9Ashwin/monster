package log

import (
	"context"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

const slowThreshold = 200 * time.Millisecond

var levelM = map[string]gormlogger.LogLevel{
	"panic": gormlogger.Silent,
	"error": gormlogger.Error,
	"warn":  gormlogger.Warn,
	"info":  gormlogger.Info,
}

func (l *slogLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	opts := *l.opts
	switch {
	case level <= gormlogger.Silent:
		opts.Level = "panic"
	case level <= gormlogger.Error:
		opts.Level = "error"
	case level <= gormlogger.Warn:
		opts.Level = "warn"
	case level <= gormlogger.Info:
		opts.Level = "info"
	}
	return NewLogger(&opts)
}

func (l *slogLogger) Info(_ context.Context, msg string, args ...any) {
	l.l.Info(formatMessage(msg, args...))
}

func (l *slogLogger) Warn(_ context.Context, msg string, args ...any) {
	l.l.Warn(formatMessage(msg, args...))
}

func (l *slogLogger) Error(_ context.Context, msg string, args ...any) {
	l.l.Error(formatMessage(msg, args...))
}

func (l *slogLogger) Trace(_ context.Context, begin time.Time, fc func() (string, int64), err error) {
	level := levelM[l.opts.Level]
	if level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	case err != nil && level >= gormlogger.Error:
		l.l.Error("sql failed", "err", err, "elapsed", elapsed, "rows", rows, "sql", sql)
	case elapsed > slowThreshold && level >= gormlogger.Warn:
		l.l.Warn("slow sql", "elapsed", elapsed, "rows", rows, "sql", sql)
	case level >= gormlogger.Info:
		l.l.Info("sql", "elapsed", elapsed, "rows", rows, "sql", sql)
	}
}
