package checker

import (
	"context"
	"testing"

	"github.com/ashwinyue/monster/internal/sms/model"
)

func BenchmarkCheckRules(b *testing.B) {
	f := NewRuleFactory()
	f.RegisterRule("A", &recordingRule{})
	f.RegisterRule("B", &recordingRule{})
	f.RegisterRule("C", &recordingRule{})

	configs := []*model.ConfigurationM{
		config("A", "10"),
		config("B", "20"),
		config("C", "30"),
	}
	rq := &Request{Mobile: "13800000000", TemplateCode: "tpl-1"}
	ctx := context.Background()

	for b.Loop() {
		if err := f.CheckRules(ctx, rq, configs); err != nil {
			b.Fatal(err)
		}
	}
}
