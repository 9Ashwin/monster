package cache

import (
	"context"
	"github.com/redis/go-redis/v9"
)

type OrgCache struct {
	base
}

func NewOrgCache(redisClient *redis.Client) *OrgCache {
	return &OrgCache{
		base: base{
			redisClient: redisClient,
			keyPrefix:   "org:",
		},
	}
}

// TODO: 这里只是一个例子
func (c *OrgCache) SetOrg(orgId int64, orgName string) error {
	return c.redisClient.Set(context.Background(), c.buildKey(orgName), orgId, 0).Err()
}
