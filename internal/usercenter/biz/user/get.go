package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
)

// Get returns one user by name.
func (b *userBiz) Get(ctx context.Context, rq *v1.GetUserRequest) (*v1.GetUserResponse, error) {
	userM, err := b.ds.Users().Fetch(ctx, map[string]any{"username": rq.Username})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrUserNotFound
		}
		return nil, fmt.Errorf("user: fetch %q: %w", rq.Username, err)
	}

	resp := &v1.GetUserResponse{}
	if err := copier.Copy(resp, userM); err != nil {
		return nil, fmt.Errorf("user: copy %q: %w", rq.Username, err)
	}
	resp.CreatedAt = userM.CreatedAt.Format("2006-01-02 15:04:05")
	resp.UpdatedAt = userM.UpdatedAt.Format("2006-01-02 15:04:05")

	return resp, nil
}
