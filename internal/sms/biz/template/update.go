package template

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// Update updates a template's information and rate-limit rules.
func (t *templateBiz) Update(ctx context.Context, id int64, rq *v1.UpdateTemplateRequest) error {
	templateM, err := t.ds.Templates().Fetch(ctx, map[string]any{"id": id})
	if err != nil {
		return fmt.Errorf("template: fetch %d: %w", id, err)
	}

	if rq.Sign != nil {
		templateM.Sign = *rq.Sign
	}
	if rq.Content != nil {
		templateM.Content = *rq.Content
	}
	if rq.Type != nil {
		templateM.Type = *rq.Type
	}
	if rq.TemplateName != nil {
		templateM.TemplateName = *rq.TemplateName
	}
	if rq.Region != nil {
		templateM.Region = *rq.Region
	}
	if rq.Providers != nil {
		templateM.Providers = *rq.Providers
	}
	if rq.Provider != nil {
		templateM.Provider = *rq.Provider
	}
	if rq.Brand != nil {
		templateM.Brand = *rq.Brand
	}
	if rq.TokenId != nil {
		templateM.TokenID = *rq.TokenId
	}
	if rq.UserId != nil {
		templateM.UserID = *rq.UserId
	}
	if rq.ExtCode != nil {
		templateM.ExtCode = *rq.ExtCode
	}
	if rq.DemanderId != nil {
		templateM.DemanderID = *rq.DemanderId
	}
	if rq.MarketingProgramId != nil {
		templateM.MarketingProgramID = *rq.MarketingProgramId
	}
	if rq.MessageType != nil {
		templateM.MessageType = *rq.MessageType
	}
	if rq.Status != nil {
		templateM.Status = *rq.Status
	}

	if err := t.ds.Templates().Update(ctx, templateM); err != nil {
		return fmt.Errorf("template: update %d: %w", id, err)
	}

	updates := map[string]*string{
		types.MessageCountForMobilePerDay:   rq.MobileCount,
		types.TimeIntervalForMobilePerDay:   rq.TimeInterval,
		types.MessageCountForTemplatePerDay: rq.TemplateCount,
	}
	if err := t.upsertConfigurations(ctx, templateM.TemplateCode, updates); err != nil {
		return err
	}

	t.invalidate(ctx, templateM.TemplateCode)
	return nil
}

func (t *templateBiz) upsertConfigurations(ctx context.Context, templateCode string, updates map[string]*string) error {
	_, existing, err := t.ds.Configurations().List(ctx, templateCode)
	if err != nil {
		return fmt.Errorf("template: list configurations %q: %w", templateCode, err)
	}

	byKey := make(map[string]*model.ConfigurationM, len(existing))
	for _, cfg := range existing {
		byKey[cfg.ConfigKey] = cfg
	}

	order := int32(0)
	for key := range updates {
		order++
		value := updates[key]
		if value == nil {
			continue
		}
		if cfg, ok := byKey[key]; ok {
			cfg.ConfigValue = *value
			if err := t.ds.Configurations().Update(ctx, cfg); err != nil {
				return fmt.Errorf("template: update configuration %q: %w", key, err)
			}
			continue
		}
		cfg := &model.ConfigurationM{
			ConfigKey:    key,
			ConfigValue:  *value,
			TemplateCode: templateCode,
			Order:        order,
		}
		if err := t.ds.Configurations().Create(ctx, cfg); err != nil {
			return fmt.Errorf("template: create configuration %q: %w", key, err)
		}
	}
	return nil
}
