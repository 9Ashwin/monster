package scene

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

const (
	templateExtCodeLimit int64 = 99999
	maxAllocateAttempts  int   = 5
)

// Create allocates or updates a scene. The endpoint is idempotent on
// (ext_code, app), which is the identity the batch service relies on.
func (s *sceneBiz) Create(ctx context.Context, rq *v1.CreateSceneRequest) (*v1.SceneReply, error) {
	app := cmp.Or(rq.App, types.SceneAppGateway)
	prolonged := rq.Prolonged

	var template *model.TemplateM
	if rq.TemplateCode != "" {
		var err error
		template, err = s.ds.Templates().Fetch(ctx, map[string]any{"template_code": rq.TemplateCode})
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errno.ErrTemplateNotFound
			}
			return nil, fmt.Errorf("scene: fetch template %q: %w", rq.TemplateCode, err)
		}
		prolonged = true
	}

	if rq.ExtCode == 0 && template != nil {
		rq.ExtCode = template.ExtCode
	}

	if rq.ExtCode != 0 {
		if err := validateExtCode(rq.ExtCode, prolonged); err != nil {
			return nil, err
		}
		return s.save(ctx, rq, template, app, rq.ExtCode, prolonged)
	}

	for attempt := 0; attempt < maxAllocateAttempts; attempt++ {
		extCode, err := s.ds.Scenes().NextExtCode(ctx, prolonged)
		if err != nil {
			if errors.Is(err, store.ErrTemplateExtCodeExhausted) {
				return nil, errno.ErrExtCodeExhausted
			}
			return nil, fmt.Errorf("scene: allocate ext code: %w", err)
		}
		reply, err := s.save(ctx, rq, template, app, extCode, prolonged)
		if err == nil {
			return reply, nil
		}
		if !errors.Is(err, errSceneConflict) {
			return nil, err
		}
	}
	return nil, errno.ErrExtCodeExhausted
}

var errSceneConflict = errors.New("scene: ext code conflict")

func (s *sceneBiz) save(
	ctx context.Context,
	rq *v1.CreateSceneRequest,
	template *model.TemplateM,
	app string,
	extCode int64,
	prolonged bool,
) (*v1.SceneReply, error) {
	existing, err := s.ds.Scenes().FetchByExtCode(ctx, extCode, app)
	switch {
	case err == nil:
		s.apply(ctx, existing, rq, template, prolonged)
		if uerr := s.ds.Scenes().Update(ctx, existing); uerr != nil {
			return nil, fmt.Errorf("scene: update scene %d: %w", extCode, uerr)
		}
		return toReply(existing), nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, fmt.Errorf("scene: fetch ext code %d: %w", extCode, err)
	}

	scene := &model.SceneM{ExtCode: extCode, App: app}
	s.apply(ctx, scene, rq, template, prolonged)
	if err := s.ds.Scenes().Create(ctx, scene); err != nil {
		if store.IsDuplicateKey(err) {
			return nil, errSceneConflict
		}
		return nil, fmt.Errorf("scene: create ext code %d: %w", extCode, err)
	}
	return toReply(scene), nil
}

func (s *sceneBiz) apply(ctx context.Context, scene *model.SceneM, rq *v1.CreateSceneRequest, template *model.TemplateM, prolonged bool) {
	scene.Prolonged = prolonged
	scene.App = cmp.Or(scene.App, rq.App, types.SceneAppGateway)
	scene.Status = cmp.Or(scene.Status, types.SceneStatusActive)
	scene.Sign = cmp.Or(rq.Sign, templateValue(template, func(t *model.TemplateM) string { return t.Sign }), scene.Sign)
	scene.Brand = cmp.Or(rq.Brand, templateValue(template, func(t *model.TemplateM) string { return t.Brand }), scene.Brand)
	scene.Account = cmp.Or(rq.Account, templateValue(template, func(t *model.TemplateM) string { return t.UserID }), scene.Account)
	scene.TokenID = cmp.Or(rq.TokenId, templateValue(template, func(t *model.TemplateM) string { return t.TokenID }), scene.TokenID)
	scene.Provider = cmp.Or(rq.Provider, templateValue(template, func(t *model.TemplateM) string { return t.Provider }), scene.Provider)
	scene.TemplateCode = cmp.Or(rq.TemplateCode, scene.TemplateCode)
	scene.MarketingProgramID = cmp.Or(rq.MarketingProgramId,
		templateValue(template, func(t *model.TemplateM) int { return t.MarketingProgramID }),
		scene.MarketingProgramID)
	if scene.MarketingProgramID == 0 && scene.Brand != "" {
		if mp, err := s.ds.MPBrands().FetchByBrand(ctx, scene.Brand); err == nil {
			scene.MarketingProgramID = mp.MarketingProgramID
		}
	}
}

func templateValue[T any](template *model.TemplateM, pick func(*model.TemplateM) T) T {
	var zero T
	if template == nil {
		return zero
	}
	return pick(template)
}

func validateExtCode(extCode int64, prolonged bool) error {
	if prolonged {
		if extCode < 1 || extCode > templateExtCodeLimit {
			return errno.ErrExtCodeInvalid
		}
		return nil
	}
	if extCode <= templateExtCodeLimit {
		return errno.ErrExtCodeInvalid
	}
	return nil
}

func toReply(scene *model.SceneM) *v1.SceneReply {
	return &v1.SceneReply{
		ID:                 scene.ID,
		ExtCode:            scene.ExtCode,
		Account:            scene.Account,
		App:                scene.App,
		Sign:               scene.Sign,
		TokenId:            scene.TokenID,
		Provider:           scene.Provider,
		MarketingProgramId: scene.MarketingProgramID,
		TemplateCode:       scene.TemplateCode,
		Brand:              scene.Brand,
		Prolonged:          scene.Prolonged,
		Status:             scene.Status,
		CreatedAt:          scene.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:          scene.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
