package biz

//go:generate mockgen -destination mock_biz.go -package biz github.com/ashwinyue/monster/internal/fakeserver/biz IBiz

import (
	"github.com/ashwinyue/monster/internal/usercenter/biz/user"
	"github.com/ashwinyue/monster/internal/usercenter/store"
	"github.com/ashwinyue/monster/pkg/token"
	"github.com/redis/go-redis/v9"
)

// IBiz defines the methods that need to be implemented in the Biz layer.
type IBiz interface {
	Users() user.IBiz
}

// Biz is a concrete implementation of the IBiz interface.
type Biz struct {
	ds  store.IStore
	rds *redis.Client
	tk  *token.Token
}

// Ensure that biz implements the IBiz interface.
var _ IBiz = (*Biz)(nil)

// NewBiz creates an instance of type IBiz.
func NewBiz(ds store.IStore, rds *redis.Client, tk *token.Token) *Biz {
	return &Biz{ds: ds, rds: rds, tk: tk}
}

// Users returns an instance that implements the IBiz interface.
func (b *Biz) Users() user.IBiz {
	return user.New(b.ds, b.rds, b.tk)
}
