package log

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactHandler(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(redactHandler{Handler: base})

	logger.Info("sent to 13800138000",
		"password", "supersecretvalue",
		"mobile", "13800138000",
		"authorization", "Bearer abc123",
		"err", errors.New("dial failed for 13800138000"),
		slog.Group("user", "phone", "13900000000", "api_key", "k-123"),
	)

	out := buf.String()
	for _, leaked := range []string{"supersecretvalue", "Bearer abc123", "k-123", "13800138000", "13900000000"} {
		if strings.Contains(out, leaked) {
			t.Errorf("log output leaked %q: %s", leaked, out)
		}
	}
	for _, masked := range []string{"138****8000", "139****0000", "****"} {
		if !strings.Contains(out, masked) {
			t.Errorf("log output missing mask %q: %s", masked, out)
		}
	}
}

func TestRedactAttrKeepsNonSensitive(t *testing.T) {
	attr := redactAttr(slog.String("templateCode", "100001"))
	if got := attr.Value.String(); got != "100001" {
		t.Errorf("non-sensitive attribute changed: %q", got)
	}
}
