//go:build integration

package checker_test

import (
	"context"
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/types"
)

func config(key, value, template string) *model.ConfigurationM {
	return &model.ConfigurationM{ConfigKey: key, ConfigValue: value, TemplateCode: template}
}

// TestRulesAgainstRealRedis exercises the Lua interval script and the counters
// against a real Redis instance, including TTL behaviour.
func TestRulesAgainstRealRedis(t *testing.T) {
	ctx := context.Background()

	container, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	addr, err := container.Endpoint(ctx, "")
	if err != nil {
		t.Fatalf("redis endpoint: %v", err)
	}
	rds := goredis.NewClient(&goredis.Options{Addr: addr})
	t.Cleanup(func() { _ = rds.Close() })

	t.Run("mobile count limit and ttl", func(t *testing.T) {
		f := checker.NewRuleFactory()
		f.RegisterRule(types.MessageCountForMobilePerDay, checker.NewMessageCountForMobileRule(rds))

		cfgs := []*model.ConfigurationM{config(types.MessageCountForMobilePerDay, "2", "tpl-count")}
		rq := &checker.Request{Mobile: "13800000000", TemplateCode: "tpl-count"}

		for i := range 2 {
			if err := f.CheckRules(ctx, rq, cfgs); err != nil {
				t.Fatalf("request %d should pass: %v", i+1, err)
			}
		}
		if err := f.CheckRules(ctx, rq, cfgs); !errors.Is(err, errno.ErrMobileCount) {
			t.Fatalf("third request: got %v, want ErrMobileCount", err)
		}

		ttl, err := rds.TTL(ctx, types.WrapperMobileCount("tpl-count", "13800000000")).Result()
		if err != nil {
			t.Fatalf("ttl: %v", err)
		}
		if ttl <= 0 || ttl > types.LimitLeftTime {
			t.Fatalf("unexpected ttl %v", ttl)
		}
	})

	t.Run("interval rejects without moving the window", func(t *testing.T) {
		f := checker.NewRuleFactory()
		f.RegisterRule(types.TimeIntervalForMobilePerDay, checker.NewTimeIntervalForMobileRule(rds))

		cfgs := []*model.ConfigurationM{config(types.TimeIntervalForMobilePerDay, "200", "tpl-interval")}
		rq := &checker.Request{Mobile: "13900000000", TemplateCode: "tpl-interval"}

		if err := f.CheckRules(ctx, rq, cfgs); err != nil {
			t.Fatalf("first request should pass: %v", err)
		}
		if err := f.CheckRules(ctx, rq, cfgs); !errors.Is(err, errno.ErrTimestampCount) {
			t.Fatalf("immediate retry: got %v, want ErrTimestampCount", err)
		}

		// If a rejected request had refreshed the timestamp, this would still be
		// rejected. It must pass once the original window has elapsed.
		time.Sleep(250 * time.Millisecond)
		if err := f.CheckRules(ctx, rq, cfgs); err != nil {
			t.Fatalf("window moved on rejection: %v", err)
		}
	})
}
