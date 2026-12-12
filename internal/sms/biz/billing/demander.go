package billing

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/store"
	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
)

// CreateDemander creates a cost center. IO must be unique.
func (b *billingBiz) CreateDemander(ctx context.Context, rq *v1.CreateDemanderRequest) (*v1.DemanderReply, error) {
	demander := &model.DemanderM{
		Category:    rq.Category,
		Brand:       rq.Brand,
		IO:          rq.IO,
		FiscalYear:  rq.FiscalYear,
		BudgetOwner: rq.BudgetOwner,
		BrandFA:     rq.BrandFA,
	}
	if err := b.ds.Demanders().Create(ctx, demander); err != nil {
		if store.IsDuplicateKey(err) {
			return nil, errno.ErrDemanderIOExists
		}
		return nil, mapError("create demander", err)
	}
	return toDemanderReply(demander), nil
}

// ListDemanders returns a filtered page of cost centers.
func (b *billingBiz) ListDemanders(ctx context.Context, rq *v1.ListDemanderRequest) (*v1.ListDemanderResponse, error) {
	filters := map[string]any{}
	if rq.Brand != "" {
		filters["brand"] = rq.Brand
	}
	if rq.IO != "" {
		filters["io"] = rq.IO
	}

	count, list, err := b.ds.Demanders().List(ctx,
		meta.WithFilter(filters),
		meta.WithLimit(rq.Limit),
		meta.WithOffset(rq.Offset),
	)
	if err != nil {
		return nil, mapError("list demanders", err)
	}

	demanders := make([]*v1.DemanderReply, 0, len(list))
	for _, item := range list {
		demanders = append(demanders, toDemanderReply(item))
	}
	return &v1.ListDemanderResponse{TotalCount: count, Demanders: demanders}, nil
}

// UpdateDemander updates a cost center.
func (b *billingBiz) UpdateDemander(ctx context.Context, id int64, rq *v1.UpdateDemanderRequest) error {
	demander, err := b.fetch(ctx, id)
	if err != nil {
		return err
	}

	if rq.Category != nil {
		demander.Category = *rq.Category
	}
	if rq.Brand != nil {
		demander.Brand = *rq.Brand
	}
	if rq.IO != nil {
		demander.IO = *rq.IO
	}
	if rq.FiscalYear != nil {
		demander.FiscalYear = *rq.FiscalYear
	}
	if rq.BudgetOwner != nil {
		demander.BudgetOwner = *rq.BudgetOwner
	}
	if rq.BrandFA != nil {
		demander.BrandFA = *rq.BrandFA
	}

	if err := b.ds.Demanders().Update(ctx, demander); err != nil {
		if store.IsDuplicateKey(err) {
			return errno.ErrDemanderIOExists
		}
		return mapError("update demander", err)
	}
	return nil
}

// DeleteDemander removes a cost center.
func (b *billingBiz) DeleteDemander(ctx context.Context, id int64) error {
	if _, err := b.fetch(ctx, id); err != nil {
		return err
	}
	if err := b.ds.Demanders().Delete(ctx, map[string]any{"id": id}); err != nil {
		return mapError("delete demander", err)
	}
	return nil
}

func (b *billingBiz) fetch(ctx context.Context, id int64) (*model.DemanderM, error) {
	demander, err := b.ds.Demanders().Fetch(ctx, map[string]any{"id": id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrDemanderNotFound
		}
		return nil, mapError("fetch demander", err)
	}
	return demander, nil
}

func toDemanderReply(item *model.DemanderM) *v1.DemanderReply {
	return &v1.DemanderReply{
		ID:          item.ID,
		Category:    item.Category,
		Brand:       item.Brand,
		IO:          item.IO,
		FiscalYear:  item.FiscalYear,
		BudgetOwner: item.BudgetOwner,
		BrandFA:     item.BrandFA,
		CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   item.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
