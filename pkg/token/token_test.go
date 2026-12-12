package token

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

const (
	testKey    = "unit-test-signing-key-0123456789"
	identity   = "identity"
	testExpire = time.Hour
)

func newTestToken(t *testing.T) *Token {
	t.Helper()
	tk, err := New(testKey, identity, testExpire)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return tk
}

func TestNewRejectsWeakConfiguration(t *testing.T) {
	if _, err := New("short", identity, time.Hour); err == nil {
		t.Fatal("expected an error for a short key")
	}
	if _, err := New(testKey, "", time.Hour); err == nil {
		t.Fatal("expected an error for an empty identity key")
	}
}

func TestSignAndParseRoundTrip(t *testing.T) {
	tk := newTestToken(t)

	signed, err := tk.Sign("alice")
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	got, err := tk.Parse(signed)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got != "alice" {
		t.Fatalf("identity = %q, want alice", got)
	}
}

func TestParseRejectsWrongKey(t *testing.T) {
	signed, err := newTestToken(t).Sign("alice")
	if err != nil {
		t.Fatal(err)
	}

	other, err := New("another-signing-key-0123456789", identity, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Parse(signed); err == nil {
		t.Fatal("expected signature verification to fail")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	expired := &Token{key: []byte(testKey), identityKey: identity, expire: -time.Minute}
	signed, err := expired.Sign("alice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newTestToken(t).Parse(signed); err == nil {
		t.Fatal("expected an expired token to be rejected")
	}
}

func TestParseRequiresExpiration(t *testing.T) {
	claims := jwt.MapClaims{identity: "alice"}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testKey))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newTestToken(t).Parse(signed); err == nil {
		t.Fatal("expected a token without exp to be rejected")
	}
}

func TestParseRejectsNoneAlgorithm(t *testing.T) {
	signed, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		identity: "alice",
		"exp":    time.Now().Add(time.Hour).Unix(),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newTestToken(t).Parse(signed); err == nil {
		t.Fatal("expected the none algorithm to be rejected")
	}
}

func TestParseRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tk := newTestToken(t)
	signed, err := tk.Sign("alice")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		header string
		want   string
	}{
		{name: "bearer token", header: "Bearer " + signed, want: "alice"},
		{name: "missing header"},
		{name: "wrong scheme", header: "Basic " + signed},
		{name: "empty bearer", header: "Bearer "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/", nil)
			if tt.header != "" {
				c.Request.Header.Set("Authorization", tt.header)
			}

			got, err := tk.ParseRequest(c)
			if tt.want == "" {
				if err == nil {
					t.Fatalf("expected an error, got identity %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseRequest: %v", err)
			}
			if got != tt.want {
				t.Fatalf("identity = %q, want %q", got, tt.want)
			}
		})
	}
}
