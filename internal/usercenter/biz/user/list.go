package user

import (
	"context"
	"fmt"

	"github.com/jinzhu/copier"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// List returns a page of users.
//
// The per-item goroutines and sync.Map round trip this used to have bought no
// parallelism (a struct copy is nanoseconds) but did drop every field except
// the timestamps. A plain loop keeps order and copies the whole record.
func (b *userBiz) List(ctx context.Context, rq *v1.ListUserRequest) (*v1.ListUserResponse, error) {
	count, list, err := b.ds.Users().List(ctx, meta.WithOffset(rq.Offset), meta.WithLimit(rq.Limit))
	if err != nil {
		log.C(ctx).Errorw(err, "failed to list users")
		return nil, fmt.Errorf("user: list: %w", err)
	}

	users := make([]*v1.UserInfo, 0, len(list))
	for _, item := range list {
		info := &v1.UserInfo{}
		if err := copier.Copy(info, item); err != nil {
			return nil, fmt.Errorf("user: copy user %d: %w", item.ID, err)
		}
		info.CreatedAt = item.CreatedAt.Format("2006-01-02 15:04:05")
		info.UpdatedAt = item.UpdatedAt.Format("2006-01-02 15:04:05")
		users = append(users, info)
	}

	log.C(ctx).Debugw("listed users", "count", len(users))
	return &v1.ListUserResponse{TotalCount: count, Users: users}, nil
}
