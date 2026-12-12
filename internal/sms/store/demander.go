package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
)

// DemanderStore manages billing cost centers.
type DemanderStore interface {
	Create(ctx context.Context, demander *model.DemanderM) error
	Fetch(ctx context.Context, filters map[string]any) (*model.DemanderM, error)
	List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.DemanderM, error)
	Update(ctx context.Context, demander *model.DemanderM) error
	Delete(ctx context.Context, filters map[string]any) error
}

type demanderStore struct {
	ds *datastore
}

func newDemanderStore(ds *datastore) *demanderStore {
	return &demanderStore{ds: ds}
}

func (d *demanderStore) db(ctx context.Context) *gorm.DB {
	return d.ds.Core(ctx)
}

func (d *demanderStore) Create(ctx context.Context, demander *model.DemanderM) error {
	return d.db(ctx).Create(demander).Error
}

func (d *demanderStore) Fetch(ctx context.Context, filters map[string]any) (*model.DemanderM, error) {
	demander := &model.DemanderM{}
	if err := d.db(ctx).Where(filters).First(demander).Error; err != nil {
		return nil, err
	}
	return demander, nil
}

func (d *demanderStore) List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.DemanderM, error) {
	o := meta.NewListOptions(opts...)

	var list []*model.DemanderM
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

func (d *demanderStore) Update(ctx context.Context, demander *model.DemanderM) error {
	return d.db(ctx).Save(demander).Error
}

func (d *demanderStore) Delete(ctx context.Context, filters map[string]any) error {
	err := d.db(ctx).Where(filters).Delete(&model.DemanderM{}).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

// MPBrandStore maps brands to marketing programs.
type MPBrandStore interface {
	Create(ctx context.Context, brand *model.MPBrandM) error
	FetchByBrand(ctx context.Context, brand string) (*model.MPBrandM, error)
	List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.MPBrandM, error)
}

type mpBrandStore struct {
	ds *datastore
}

func newMPBrandStore(ds *datastore) *mpBrandStore {
	return &mpBrandStore{ds: ds}
}

func (d *mpBrandStore) db(ctx context.Context) *gorm.DB {
	return d.ds.Core(ctx)
}

func (d *mpBrandStore) Create(ctx context.Context, brand *model.MPBrandM) error {
	return d.db(ctx).Create(brand).Error
}

func (d *mpBrandStore) FetchByBrand(ctx context.Context, brand string) (*model.MPBrandM, error) {
	item := &model.MPBrandM{}
	if err := d.db(ctx).Where("brand = ?", brand).First(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (d *mpBrandStore) List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.MPBrandM, error) {
	o := meta.NewListOptions(opts...)

	var list []*model.MPBrandM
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
