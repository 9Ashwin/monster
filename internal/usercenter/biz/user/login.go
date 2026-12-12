package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/auth"
	"github.com/ashwinyue/monster/pkg/log"
)

// Login verifies credentials and issues a token.
//
// A missing user and a wrong password return the same public error so the
// endpoint cannot be used to enumerate accounts, while infrastructure failures
// stay distinguishable in logs and to the caller.
func (b *userBiz) Login(ctx context.Context, rq *v1.LoginRequest) (*v1.LoginResponse, error) {
	user, err := b.ds.Users().Fetch(ctx, map[string]any{"username": rq.Username})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrPasswordIncorrect
		}
		log.C(ctx).Errorw(err, "login: fetch user")
		return nil, errno.ErrDatabaseOperation
	}

	if err := auth.Compare(user.Password, rq.Password); err != nil {
		return nil, errno.ErrPasswordIncorrect
	}

	t, err := b.tk.Sign(rq.Username)
	if err != nil {
		log.C(ctx).Errorw(err, "login: sign token")
		return nil, fmt.Errorf("%w: %w", errno.ErrSignToken, err)
	}

	return &v1.LoginResponse{Token: t}, nil
}
