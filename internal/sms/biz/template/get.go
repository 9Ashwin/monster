package template

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// Get retrieves a template together with its rate-limit configuration.
func (t *templateBiz) Get(ctx context.Context, id int64) (*v1.TemplateReply, error) {
	templateM, err := t.ds.Templates().Fetch(ctx, map[string]any{"id": id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("template: fetch %d: %w", id, err)
	}

	reply := toTemplateReply(templateM)

	_, cfgList, err := t.ds.Configurations().List(ctx, templateM.TemplateCode)
	if err != nil {
		return nil, fmt.Errorf("template: list configuration %q: %w", templateM.TemplateCode, err)
	}

	for _, cfg := range cfgList {
		switch cfg.ConfigKey {
		case types.TimeIntervalForMobilePerDay:
			reply.TimeInterval = cfg.ConfigValue
		case types.MessageCountForMobilePerDay:
			reply.MobileCount = cfg.ConfigValue
		case types.MessageCountForTemplatePerDay:
			reply.TemplateCount = cfg.ConfigValue
		}
	}

	return reply, nil
}
