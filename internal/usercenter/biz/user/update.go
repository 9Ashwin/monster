package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
)

// Update applies the optional fields of rq to an existing user.
func (b *userBiz) Update(ctx context.Context, rq *v1.UpdateUserRequest) error {
	userM, err := b.ds.Users().Fetch(ctx, map[string]any{"username": rq.Username})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errno.ErrUserNotFound
		}
		return fmt.Errorf("user: fetch %q: %w", rq.Username, err)
	}

	if rq.Email != nil {
		userM.Email = *rq.Email
	}
	if rq.Nickname != nil {
		userM.Nickname = *rq.Nickname
	}
	if rq.Phone != nil {
		userM.Phone = *rq.Phone
	}

	if err := b.ds.Users().Update(ctx, userM); err != nil {
		return fmt.Errorf("user: update %q: %w", rq.Username, err)
	}
	return nil
}
