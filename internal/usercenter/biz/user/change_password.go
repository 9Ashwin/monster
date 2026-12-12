package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/auth"
)

// ChangePassword verifies the old password and stores the new one as a hash.
func (b *userBiz) ChangePassword(ctx context.Context, username string, rq *v1.ChangePasswordRequest) error {
	userM, err := b.ds.Users().Fetch(ctx, map[string]any{"username": username})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errno.ErrUserNotFound
		}
		return fmt.Errorf("user: fetch %q: %w", username, err)
	}

	if err := auth.Compare(userM.Password, rq.OldPassword); err != nil {
		return errno.ErrPasswordIncorrect
	}

	hashed, err := auth.Encrypt(rq.NewPassword)
	if err != nil {
		return fmt.Errorf("user: hash password: %w", err)
	}
	userM.Password = hashed

	if err := b.ds.Users().Update(ctx, userM); err != nil {
		return fmt.Errorf("user: update password: %w", err)
	}
	return nil
}
