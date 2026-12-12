package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// HistoryAggregate is one billing dimension aggregated from sms_history.
type HistoryAggregate struct {
	ExtCode            int64  `gorm:"column:ext_code"`
	Brand              string `gorm:"column:brand"`
	MarketingProgramID int    `gorm:"column:marketing_program_id"`
	DemanderID         int64  `gorm:"column:demander_id"`
	Provider           string `gorm:"column:provider"`
	MessageType        string `gorm:"column:message_type"`
	Region             string `gorm:"column:region"`
	DeliveryNum        int    `gorm:"column:delivery_num"`
	SucceedNum         int    `gorm:"column:succeed_num"`
	ReachedNum         int    `gorm:"column:reached_num"`
	Parts              int    `gorm:"column:parts"`
}

// HistoryStore defines the interface for managing user data storage.
type HistoryStore interface {
	// Create adds a new user record to the database.
	Create(ctx context.Context, history *model.HistoryM) error
	// List returns a slice of user records based on the specified query conditions.
	List(ctx context.Context, opts ...meta.ListOption) (int64, []*model.HistoryM, error)
	// Get retrieves a user record by userID and username.
	Get(ctx context.Context, userID string, username string) (*model.HistoryM, error)
	// Update modifies an existing user record.
	Update(ctx context.Context, history *model.HistoryM) error
	// Delete removes a user record using the provided filters.
	Delete(ctx context.Context, filters map[string]any) error

	// Extensions
	// Fetch retrieves a user record using provided filters.
	Fetch(ctx context.Context, filters map[string]any) (*model.HistoryM, error)
	// GetByUsername retrieves a user record using username as the query condition.
	GetByUsername(ctx context.Context, username string) (*model.HistoryM, error)
	// AggregateDaily groups messages sent in [from, to) for billing.
	AggregateDaily(ctx context.Context, from, to time.Time, reachStatuses []string) ([]*HistoryAggregate, error)
	// Search returns message history matching the supplied filters.
	Search(ctx context.Context, filter HistoryFilter) (int64, []*model.HistoryM, error)
}

// HistoryFilter selects message history for the admin API.
type HistoryFilter struct {
	Mobile       string
	Status       string
	ReportStatus string
	TemplateID   int64
	ExtCode      int64
	StartTime    time.Time
	EndTime      time.Time
	Limit        int
	Offset       int
}

// userStore is an implementation of the UserStore interface using a datastore.
type historyStore struct {
	ds *datastore
}

// newUserStore returns a new instance of userStore with the provided datastore.
func newHistoryStore(ds *datastore) *historyStore {
	return &historyStore{ds}
}

// db is an alias for d.ds.Core(ctx context.Context).
// It returns a pointer to a gorm.DB instance.
func (d *historyStore) db(ctx context.Context) *gorm.DB {
	return d.ds.Core(ctx)
}

// Create adds a new user record to the database.
func (d *historyStore) Create(ctx context.Context, history *model.HistoryM) error {
	return d.db(ctx).Create(&history).Error
}

// List returns a slice of user records based on the specified query conditions
// along with the total number of records that match the given filters.
func (d *historyStore) List(ctx context.Context, opts ...meta.ListOption) (count int64, ret []*model.HistoryM, err error) {
	o := meta.NewListOptions(opts...)

	ans := d.db(ctx).
		Where(o.Filters).
		Offset(o.Offset).
		Limit(o.Limit).
		Order("id desc").
		Find(&ret).
		Offset(-1).
		Limit(-1).
		Count(&count)

	return count, ret, ans.Error
}

// Fetch retrieves a user record from the database using the provided filters.
func (d *historyStore) Fetch(ctx context.Context, filters map[string]any) (*model.HistoryM, error) {
	user := &model.HistoryM{}
	if err := d.db(ctx).Where(filters).First(&user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Get retrieves a user record by userID and username.
func (d *historyStore) Get(ctx context.Context, userID string, username string) (*model.HistoryM, error) {
	return d.Fetch(ctx, map[string]any{"user_id": userID, "username": username})
}

// GetByUsername retrieves a user record using the provided username.
func (d *historyStore) GetByUsername(ctx context.Context, username string) (*model.HistoryM, error) {
	return d.Fetch(ctx, map[string]any{"username": username})
}

// Update modifies an existing user record in the database.
func (d *historyStore) Update(ctx context.Context, history *model.HistoryM) error {
	return d.db(ctx).Save(history).Error
}

// AggregateDaily groups messages by billing dimension.
func (d *historyStore) AggregateDaily(ctx context.Context, from, to time.Time, reachStatuses []string) ([]*HistoryAggregate, error) {
	var rows []*HistoryAggregate

	query := d.db(ctx).Model(&model.HistoryM{}).
		Select(`ext_code, brand, marketing_program_id, demander_id, provider, message_type, region,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) AS delivery_num,
			SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) AS succeed_num,
			SUM(CASE WHEN report_status IN ? THEN 1 ELSE 0 END) AS reached_num,
			SUM(CASE WHEN status = ? THEN parts ELSE 0 END) AS parts`,
			types.StatusSuccess, types.StatusSuccess, reachStatuses, types.StatusSuccess).
		Where("send_time >= ? AND send_time < ?", from, to).
		Group("ext_code, brand, marketing_program_id, demander_id, provider, message_type, region")

	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// Search returns message history matching the supplied filters.
func (d *historyStore) Search(ctx context.Context, filter HistoryFilter) (int64, []*model.HistoryM, error) {
	query := d.db(ctx).Model(&model.HistoryM{})
	if filter.Mobile != "" {
		query = query.Where("mobile = ?", filter.Mobile)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.ReportStatus != "" {
		query = query.Where("report_status = ?", filter.ReportStatus)
	}
	if filter.TemplateID > 0 {
		query = query.Where("message_template_id = ?", filter.TemplateID)
	}
	if filter.ExtCode > 0 {
		query = query.Where("ext_code = ?", filter.ExtCode)
	}
	if !filter.StartTime.IsZero() {
		query = query.Where("send_time >= ?", filter.StartTime)
	}
	if !filter.EndTime.IsZero() {
		query = query.Where("send_time <= ?", filter.EndTime)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, nil, err
	}

	limit := filter.Limit
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var list []*model.HistoryM
	err := query.Order("id desc").Limit(limit).Offset(offset).Find(&list).Error
	return count, list, err
}

// Delete removes a user record from the database using the provided filters.
// It returns an error if the deletion process encounters an issue other than a missing record.
func (d *historyStore) Delete(ctx context.Context, filters map[string]any) error {
	err := d.db(ctx).Where(filters).Delete(&model.HistoryM{}).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return nil
}
