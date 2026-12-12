package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
)

// SceneStore manages ext-code scenes.
type SceneStore interface {
	Create(ctx context.Context, scene *model.SceneM) error
	FetchByExtCode(ctx context.Context, extCode int64, app string) (*model.SceneM, error)
	List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.SceneM, error)
	Update(ctx context.Context, scene *model.SceneM) error
	Delete(ctx context.Context, filters map[string]any) error
	NextExtCode(ctx context.Context, prolonged bool) (int64, error)
}

type sceneStore struct {
	ds *datastore
}

func newSceneStore(ds *datastore) *sceneStore {
	return &sceneStore{ds: ds}
}

func (d *sceneStore) db(ctx context.Context) *gorm.DB {
	return d.ds.Core(ctx)
}

// Create inserts a scene. A duplicate (ext_code, app) pair is returned to the
// caller so the allocator can retry with the next candidate.
func (d *sceneStore) Create(ctx context.Context, scene *model.SceneM) error {
	return d.db(ctx).Create(scene).Error
}

// FetchByExtCode returns the scene for an ext code and application.
func (d *sceneStore) FetchByExtCode(ctx context.Context, extCode int64, app string) (*model.SceneM, error) {
	scene := &model.SceneM{}
	err := d.db(ctx).Where("ext_code = ? AND app = ?", extCode, app).First(scene).Error
	if err != nil {
		return nil, err
	}
	return scene, nil
}

// List returns scenes matching the supplied filters.
func (d *sceneStore) List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.SceneM, error) {
	o := meta.NewListOptions(opts...)

	var list []*model.SceneM
	var count int64

	err := d.db(ctx).
		Where(o.Filters).
		Offset(o.Offset).
		Limit(o.Limit).
		Order("id desc").
		Find(&list).
		Offset(-1).
		Limit(-1).
		Count(&count).Error

	return count, list, err
}

// Update saves an existing scene.
func (d *sceneStore) Update(ctx context.Context, scene *model.SceneM) error {
	return d.db(ctx).Save(scene).Error
}

// Delete removes scenes matching the filters.
func (d *sceneStore) Delete(ctx context.Context, filters map[string]any) error {
	err := d.db(ctx).Where(filters).Delete(&model.SceneM{}).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

// NextExtCode returns the next free ext code in the requested range.
//
// Template scenes use 1-99999 and campaign scenes start at 100000. The unique
// index on (ext_code, app) is the final guard against concurrent allocation.
func (d *sceneStore) NextExtCode(ctx context.Context, prolonged bool) (int64, error) {
	var maxCode int64
	query := d.db(ctx).Model(&model.SceneM{}).Select("COALESCE(MAX(ext_code), 0)")
	if prolonged {
		query = query.Where("prolonged = ? AND ext_code < ?", true, templateExtCodeLimit+1)
	} else {
		query = query.Where("ext_code > ?", templateExtCodeLimit)
	}
	if err := query.Scan(&maxCode).Error; err != nil {
		return 0, err
	}

	next := maxCode + 1
	if prolonged && next > templateExtCodeLimit {
		return 0, ErrTemplateExtCodeExhausted
	}
	if !prolonged && next <= templateExtCodeLimit {
		next = templateExtCodeLimit + 1
	}
	return next, nil
}
