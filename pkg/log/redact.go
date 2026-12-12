package log

import (
	"context"
	"log/slog"
	"strings"

	"github.com/ashwinyue/monster/pkg/desensitize"
)

// sensitiveMarkers are matched against a normalized attribute key. Any key
// containing one of them is replaced with a fixed placeholder so credentials
// never reach log storage.
var sensitiveMarkers = []string{
	"password", "passwd", "secret", "token", "authorization", "cookie",
	"apikey", "accesskey", "credential", "jwt", "session",
}

// phoneMarkers select attributes that carry a phone number; those are masked
// with the phone helper instead of being dropped entirely.
var phoneMarkers = []string{"mobile", "phone", "phonenumber", "msisdn", "tel"}

func normalizeKey(key string) string {
	key = strings.ToLower(key)
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, "_", "")
	return key
}

// IsSensitiveKey reports whether a config or log key holds a credential.
// Callers that print configuration should use it to avoid echoing secrets.
func IsSensitiveKey(key string) bool {
	return isSensitiveKey(key)
}

func isSensitiveKey(key string) bool {
	k := normalizeKey(key)
	for _, marker := range sensitiveMarkers {
		if strings.Contains(k, marker) {
			return true
		}
	}
	return false
}

func isPhoneKey(key string) bool {
	k := normalizeKey(key)
	for _, marker := range phoneMarkers {
		if strings.Contains(k, marker) {
			return true
		}
	}
	return false
}

// redactAttr masks a single attribute, recursing into groups.
func redactAttr(a slog.Attr) slog.Attr {
	if a.Key == "" {
		return a
	}

	v := a.Value.Resolve()
	switch v.Kind() {
	case slog.KindGroup:
		group := v.Group()
		redacted := make([]slog.Attr, len(group))
		for i, item := range group {
			redacted[i] = redactAttr(item)
		}
		a.Value = slog.GroupValue(redacted...)
		return a
	case slog.KindString:
		switch {
		case isSensitiveKey(a.Key):
			a.Value = slog.StringValue(desensitize.Mask)
		case isPhoneKey(a.Key):
			a.Value = slog.StringValue(desensitize.Phone(v.String()))
		default:
			a.Value = slog.StringValue(desensitize.Text(v.String()))
		}
		return a
	default:
		if isSensitiveKey(a.Key) || isPhoneKey(a.Key) {
			a.Value = slog.StringValue(desensitize.Mask)
			return a
		}
		if err, ok := v.Any().(error); ok {
			a.Value = slog.StringValue(desensitize.Text(err.Error()))
		}
		return a
	}
}

// redactHandler wraps a slog.Handler and masks sensitive attributes and phone
// numbers on every record, including records emitted through WithAttrs.
type redactHandler struct {
	slog.Handler
}

func (h redactHandler) Handle(ctx context.Context, r slog.Record) error {
	out := slog.NewRecord(r.Time, r.Level, desensitize.Text(r.Message), r.PC)
	r.Attrs(func(a slog.Attr) bool {
		out.AddAttrs(redactAttr(a))
		return true
	})
	return h.Handler.Handle(ctx, out)
}

func (h redactHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	redacted := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		redacted[i] = redactAttr(a)
	}
	return redactHandler{Handler: h.Handler.WithAttrs(redacted)}
}

func (h redactHandler) WithGroup(name string) slog.Handler {
	return redactHandler{Handler: h.Handler.WithGroup(name)}
}
