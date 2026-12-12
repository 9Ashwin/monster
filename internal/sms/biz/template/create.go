package template

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/types"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

const templateExtCodeLimit int64 = 99999

// Create creates a template, its rate-limit rules and the matching long-lived
// scene in one transaction.
func (t *templateBiz) Create(ctx context.Context, rq *v1.CreateTemplateRequest) (*v1.CreateTemplateResponse, error) {
	templateCode, err := t.allocateExtCode(ctx, rq.ExtCode)
	if err != nil {
		return nil, err
	}

	marketingProgramID := rq.MarketingProgramId
	if marketingProgramID == 0 && rq.Brand != "" {
		if mp, err := t.ds.MPBrands().FetchByBrand(ctx, rq.Brand); err == nil {
			marketingProgramID = mp.MarketingProgramID
		}
	}

	templateM := &model.TemplateM{
		TemplateName:       rq.TemplateName,
		TemplateCode:       rq.TemplateCode,
		Type:               cmp.Or(rq.TemplateType, types.CommonMessage),
		Content:            rq.Content,
		Sign:               rq.Sign,
		Brand:              rq.Brand,
		Provider:           rq.Provider,
		Providers:          rq.Providers,
		TokenID:            rq.TokenId,
		UserID:             rq.UserId,
		ExtCode:            templateCode,
		DemanderID:         rq.DemanderId,
		MarketingProgramID: marketingProgramID,
		MessageType:        cmp.Or(rq.MessageType, types.MessageTypeSMS),
		Region:             cmp.Or(rq.Region, "CN"),
		Status:             types.TemplateStatusActive,
	}

	err = t.ds.TX(ctx, func(ctx context.Context) error {
		if err := t.ds.Templates().Create(ctx, templateM); err != nil {
			return err
		}

		configurationsM := []*model.ConfigurationM{
			{
				ConfigKey:    types.MessageCountForMobilePerDay,
				ConfigValue:  cmp.Or(rq.MobileCount, "5"),
				TemplateCode: rq.TemplateCode,
				Order:        1,
			},
			{
				ConfigKey:    types.TimeIntervalForMobilePerDay,
				ConfigValue:  cmp.Or(rq.TimeInterval, "60000"),
				TemplateCode: rq.TemplateCode,
				Order:        2,
			},
			{
				ConfigKey:    types.MessageCountForTemplatePerDay,
				ConfigValue:  cmp.Or(rq.TemplateCount, "1000"),
				TemplateCode: rq.TemplateCode,
				Order:        3,
			},
		}
		if err := t.ds.Configurations().CreateBatch(ctx, configurationsM); err != nil {
			return err
		}

		scene := &model.SceneM{
			ExtCode:            templateCode,
			Account:            rq.UserId,
			App:                types.SceneAppGateway,
			Sign:               rq.Sign,
			TokenID:            rq.TokenId,
			Provider:           rq.Provider,
			MarketingProgramID: marketingProgramID,
			TemplateCode:       rq.TemplateCode,
			Brand:              rq.Brand,
			Prolonged:          true,
			Status:             types.SceneStatusActive,
		}
		return t.ds.Scenes().Create(ctx, scene)
	})
	if err != nil {
		return nil, fmt.Errorf("template: create %q: %w", rq.TemplateCode, err)
	}

	return &v1.CreateTemplateResponse{OrderID: templateM.TemplateCode, ExtCode: templateM.ExtCode}, nil
}

// allocateExtCode returns a long-lived ext code (0-99999), allocating one when
// the request does not carry a valid value.
func (t *templateBiz) allocateExtCode(ctx context.Context, requested int64) (int64, error) {
	if requested != 0 {
		if requested < 1 || requested > templateExtCodeLimit {
			return 0, errno.ErrExtCodeInvalid
		}
		scene, err := t.ds.Scenes().FetchByExtCode(ctx, requested, types.SceneAppGateway)
		switch {
		case err == nil && scene.TemplateCode == "":
			return requested, nil
		case err == nil:
			return 0, errno.ErrSceneAlreadyExist
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return 0, fmt.Errorf("template: check ext code %d: %w", requested, err)
		}
		return requested, nil
	}

	extCode, err := t.ds.Scenes().NextExtCode(ctx, true)
	if err != nil {
		if errors.Is(err, store.ErrTemplateExtCodeExhausted) {
			return 0, errno.ErrExtCodeExhausted
		}
		return 0, fmt.Errorf("template: allocate ext code: %w", err)
	}
	return extCode, nil
}
