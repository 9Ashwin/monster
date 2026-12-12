package checker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// fakeRedis records calls and returns canned results.
type fakeRedis struct {
	incrVal     int64
	incrErr     error
	expireErr   error
	evalVal     int64
	evalErr     error
	expireCalls int
	evalKeys    []string
	evalArgs    []any
}

func (f *fakeRedis) Incr(_ context.Context, _ string) *redis.IntCmd {
	return redis.NewIntResult(f.incrVal, f.incrErr)
}

func (f *fakeRedis) Expire(_ context.Context, _ string, _ time.Duration) *redis.BoolCmd {
	f.expireCalls++
	return redis.NewBoolResult(f.expireErr == nil, f.expireErr)
}

func (f *fakeRedis) Eval(_ context.Context, _ string, keys []string, args ...any) *redis.Cmd {
	f.evalKeys = keys
	f.evalArgs = args
	return redis.NewCmdResult(f.evalVal, f.evalErr)
}

func TestMessageCountForMobileRule(t *testing.T) {
	tests := []struct {
		name      string
		rds       *fakeRedis
		limit     int64
		wantErr   error
		wantExpir int
	}{
		{name: "first message sets ttl", rds: &fakeRedis{incrVal: 1}, limit: 2, wantExpir: 1},
		{name: "at limit allowed", rds: &fakeRedis{incrVal: 2}, limit: 2, wantExpir: 0},
		{name: "over limit rejected", rds: &fakeRedis{incrVal: 3}, limit: 2, wantErr: errno.ErrMobileCount},
		{name: "redis failure surfaces", rds: &fakeRedis{incrErr: errors.New("down")}, limit: 2},
		{name: "ttl failure surfaces", rds: &fakeRedis{incrVal: 1, expireErr: errors.New("down")}, limit: 2, wantExpir: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := NewMessageCountForMobileRule(tt.rds)
			err := rule.isValid(context.Background(), &Request{Mobile: "138", TemplateCode: "tpl", LimitValue: tt.limit})

			switch {
			case tt.wantErr != nil:
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got %v, want %v", err, tt.wantErr)
				}
			case tt.name == "redis failure surfaces" || tt.name == "ttl failure surfaces":
				if err == nil {
					t.Fatal("expected an infrastructure error")
				}
			default:
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
			if tt.rds.expireCalls != tt.wantExpir {
				t.Fatalf("Expire called %d times, want %d", tt.rds.expireCalls, tt.wantExpir)
			}
		})
	}
}

func TestMessageCountForTemplateRule(t *testing.T) {
	rule := NewMessageCountForTemplateRule(&fakeRedis{incrVal: 5})
	if err := rule.isValid(context.Background(), &Request{TemplateCode: "tpl", LimitValue: 5}); err != nil {
		t.Fatalf("at limit should pass: %v", err)
	}

	rule = NewMessageCountForTemplateRule(&fakeRedis{incrVal: 6})
	if err := rule.isValid(context.Background(), &Request{TemplateCode: "tpl", LimitValue: 5}); !errors.Is(err, errno.ErrTemplateCount) {
		t.Fatalf("got %v, want ErrTemplateCount", err)
	}
}

func TestTimeIntervalForMobileRule(t *testing.T) {
	t.Run("allowed", func(t *testing.T) {
		rds := &fakeRedis{evalVal: 1}
		rule := NewTimeIntervalForMobileRule(rds)
		if err := rule.isValid(context.Background(), &Request{Mobile: "138", TemplateCode: "tpl", LimitValue: 60000}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(rds.evalKeys) != 1 || rds.evalKeys[0] != types.WrapperTimeInterval("tpl", "138") {
			t.Fatalf("unexpected key: %v", rds.evalKeys)
		}
		if len(rds.evalArgs) != 3 {
			t.Fatalf("expected now/limit/ttl args, got %v", rds.evalArgs)
		}
		if rds.evalArgs[1] != int64(60000) {
			t.Fatalf("limit arg = %v, want 60000", rds.evalArgs[1])
		}
	})

	t.Run("too frequent", func(t *testing.T) {
		rule := NewTimeIntervalForMobileRule(&fakeRedis{evalVal: 0})
		err := rule.isValid(context.Background(), &Request{Mobile: "138", TemplateCode: "tpl", LimitValue: 60000})
		if !errors.Is(err, errno.ErrTimestampCount) {
			t.Fatalf("got %v, want ErrTimestampCount", err)
		}
	})

	t.Run("redis failure", func(t *testing.T) {
		rule := NewTimeIntervalForMobileRule(&fakeRedis{evalErr: errors.New("down")})
		if err := rule.isValid(context.Background(), &Request{LimitValue: 1}); err == nil {
			t.Fatal("expected an infrastructure error")
		}
	})
}
