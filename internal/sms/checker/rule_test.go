package checker

import (
	"context"
	"errors"
	"testing"

	"github.com/ashwinyue/monster/internal/sms/model"
)

// recordingRule captures the Request it was given and returns a preset error.
type recordingRule struct {
	got []Request
	err error
}

func (r *recordingRule) isValid(_ context.Context, rq *Request) error {
	r.got = append(r.got, *rq)
	return r.err
}

func config(key, value string) *model.ConfigurationM {
	return &model.ConfigurationM{ConfigKey: key, ConfigValue: value, TemplateCode: "tpl-1"}
}

func TestCheckRulesPassesRequestToEveryRule(t *testing.T) {
	first, second := &recordingRule{}, &recordingRule{}
	f := NewRuleFactory()
	f.RegisterRule("A", first)
	f.RegisterRule("B", second)

	rq := &Request{Mobile: "13800000000", TemplateCode: "tpl-1"}
	if err := f.CheckRules(context.Background(), rq, []*model.ConfigurationM{
		config("A", "10"),
		config("B", "20"),
	}); err != nil {
		t.Fatalf("CheckRules: %v", err)
	}

	want := Request{Mobile: "13800000000", TemplateCode: "tpl-1", LimitValue: 10}
	if len(first.got) != 1 || first.got[0] != want {
		t.Fatalf("first rule got %+v, want %+v", first.got, want)
	}
	if len(second.got) != 1 || second.got[0].LimitValue != 20 {
		t.Fatalf("second rule got %+v, want limit 20", second.got)
	}
	if rq.LimitValue != 0 {
		t.Fatalf("CheckRules mutated caller request: %+v", rq)
	}
}

func TestCheckRulesErrors(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name    string
		rules   map[string]Rule
		configs []*model.ConfigurationM
		wantErr error
	}{
		{
			name:    "no configuration",
			rules:   map[string]Rule{},
			configs: nil,
		},
		{
			name:    "unknown rule",
			rules:   map[string]Rule{},
			configs: []*model.ConfigurationM{config("MISSING", "1")},
		},
		{
			name:    "non-numeric limit",
			rules:   map[string]Rule{"A": &recordingRule{}},
			configs: []*model.ConfigurationM{config("A", "ten")},
		},
		{
			name:    "non-positive limit",
			rules:   map[string]Rule{"A": &recordingRule{}},
			configs: []*model.ConfigurationM{config("A", "0")},
		},
		{
			name:    "rule rejects",
			rules:   map[string]Rule{"A": &recordingRule{err: boom}},
			configs: []*model.ConfigurationM{config("A", "1")},
			wantErr: boom,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewRuleFactory()
			for key, rule := range tt.rules {
				f.RegisterRule(key, rule)
			}

			err := f.CheckRules(context.Background(), &Request{}, tt.configs)
			if err == nil {
				t.Fatal("expected an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRegisterRuleRejectsDuplicatesAndNils(t *testing.T) {
	f := NewRuleFactory()
	f.RegisterRule("A", &recordingRule{})

	t.Run("duplicate", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on duplicate registration")
			}
		}()
		f.RegisterRule("A", &recordingRule{})
	})

	t.Run("nil", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil rule")
			}
		}()
		f.RegisterRule("B", nil)
	})
}
