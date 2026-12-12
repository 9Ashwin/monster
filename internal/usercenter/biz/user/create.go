package user

import (
	"context"
	"fmt"
	"strings"

	"github.com/jinzhu/copier"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/usercenter/model"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/auth"
)

// Create registers a user. The password is stored as a bcrypt hash; storing the
// plaintext would make login impossible because Compare expects a hash.
func (b *userBiz) Create(ctx context.Context, rq *v1.CreateUserRequest) (*v1.CreateUserResponse, error) {
	var userM model.UserM
	if err := copier.Copy(&userM, rq); err != nil {
		return nil, fmt.Errorf("%w: copy user: %w", errno.ErrInvalidParameter, err)
	}

	hashed, err := auth.Encrypt(rq.Password)
	if err != nil {
		return nil, fmt.Errorf("user: hash password: %w", err)
	}
	userM.Password = hashed
	if userM.Status == "" {
		userM.Status = "active"
	}

	if err := b.ds.Users().Create(ctx, &userM); err != nil {
		if isDuplicate(err) {
			return nil, errno.ErrUserAlreadyExist
		}
		return nil, fmt.Errorf("user: create: %w", err)
	}

	return &v1.CreateUserResponse{UserID: userM.ID}, nil
}

func isDuplicate(err error) bool {
	return strings.Contains(err.Error(), "Duplicate entry")
}
