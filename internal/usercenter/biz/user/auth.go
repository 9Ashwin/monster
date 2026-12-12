package user

import (
	"context"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/log"
)

// Authorize verifies the provided token and returns the user ID associated with it.
func (b *userBiz) Authorize(ctx context.Context, rq *v1.AuthzRequest) (*v1.AuthzResponse, error) {
	username, err := b.tk.Parse(rq.Token)
	if err != nil {
		log.C(ctx).Errorw(err, "authorize: parse token")
		return nil, errno.ErrTokenInvalid
	}
	return &v1.AuthzResponse{UserId: username}, nil
}
