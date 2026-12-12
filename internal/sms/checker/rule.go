package checker

import (
	"context"
	"fmt"
	"strconv"

	"github.com/ashwinyue/monster/internal/sms/model"
)

// Request is the subject of a rate-limit check: who is sending, through which
// template, and what the configured limit for the current rule is.
type Request struct {
	Mobile       string
	TemplateCode string
	LimitValue   int64
}

// Rule validates a single rate-limit dimension (per mobile, per template or
// per interval). Implementations are stateless and safe for concurrent use.
type Rule interface {
	isValid(ctx context.Context, rq *Request) error
}

// RuleFactory maps a configuration key to the Rule that enforces it.
//
// Callers only need CheckRules: registration happens once at startup, and the
// factory decides which rules apply from the template's configuration rows.
type RuleFactory struct {
	rules map[string]Rule
}

// NewRuleFactory creates an empty RuleFactory.
func NewRuleFactory() *RuleFactory {
	return &RuleFactory{rules: make(map[string]Rule)}
}

// RegisterRule binds a rule to a configuration key. Registering the same key
// twice is a programming error and fails fast instead of silently overriding.
func (rf *RuleFactory) RegisterRule(key string, rule Rule) {
	if rule == nil {
		panic("checker: nil rule for " + key)
	}
	if _, exists := rf.rules[key]; exists {
		panic("checker: duplicate rule for " + key)
	}
	rf.rules[key] = rule
}

// CheckRules validates rq against every configuration row attached to the
// template. Every row must carry a registered rule and a valid limit;
// misconfiguration is reported as an error instead of being skipped.
func (rf *RuleFactory) CheckRules(ctx context.Context, rq *Request, cfgList []*model.ConfigurationM) error {
	if len(cfgList) == 0 {
		return fmt.Errorf("checker: no configuration for template %q", rq.TemplateCode)
	}

	for _, cfg := range cfgList {
		rule, err := rf.ruleFor(cfg.ConfigKey)
		if err != nil {
			return err
		}

		limit, err := strconv.ParseInt(cfg.ConfigValue, 10, 64)
		if err != nil {
			return fmt.Errorf("checker: invalid limit %q for %q: %w", cfg.ConfigValue, cfg.ConfigKey, err)
		}
		if limit <= 0 {
			return fmt.Errorf("checker: non-positive limit %d for %q", limit, cfg.ConfigKey)
		}

		check := *rq
		check.LimitValue = limit
		if err := rule.isValid(ctx, &check); err != nil {
			return err
		}
	}

	return nil
}

func (rf *RuleFactory) ruleFor(key string) (Rule, error) {
	rule, exists := rf.rules[key]
	if !exists {
		return nil, fmt.Errorf("checker: unknown rule %q", key)
	}
	return rule, nil
}
