package redislock

/*
import (
	"context"
	"time"

	"example.com/go-lib/async"
	"example.com/go-lib/dto"
	"example.com/go-lib/errcode"
	"example.com/go-lib/logI"
	"example.com/go-lib/utils"
)

// UniqueTask
//
//	用于确保相同任务只有一个在运行
type UniqueTask struct {
	ctx       context.Context
	Key       string
	stopHeart chan bool // 停止重置过期时间
}

func NewUniqueTask(ctx context.Context) *UniqueTask {
	return &UniqueTask{ctx: ctx}
}

// Start
//
//	设置任务开始
//	@param taskKey, redis key
//	@param keyExpire, redis key的过期时间
//	@param keepHeart, 用于维持redis key存在, 避免任务还未结束时redis key过期
func (u *UniqueTask) Start(taskKey string, keyExpire, keepHeart time.Duration) error {
	ok, err := _redis.SetNX(u.ctx, taskKey, utils.GetIP(), keyExpire).Result()
	if err != nil {
		if _logger != nil {
			_logger.FieldsWarn(logI.NewResultFields(u.ctx, nil, "检查任务是否已在运行中时异常, redisKey="+taskKey+", err="+err.Error()))
		}
		return errcode.SystemError.Message("设置redis key失败")
	}
	if !ok {
		return errcode.TaskExist.Message("该同步任务已在处理中")
	}
	u.Key = taskKey
	if keepHeart > 0 {
		u.stopHeart = make(chan bool)
		async.ExecCtxRecover(func(c context.Context) {
			// 定时器用于延长redis key, 避免在同步过程中key消失
			ticker := time.NewTicker(keepHeart)
			for {
				select {
				case <-ticker.C:
					_ = u.Keep(keyExpire)
				case <-u.stopHeart:
					ticker.Stop()
					return
				}
			}
		}, dto.CloneContext(u.ctx), _logger)
	}
	return nil
}

// Keep
//
//	保持任务还在运行中状态
func (u *UniqueTask) Keep(expire time.Duration) error {
	if len(u.Key) > 0 {
		_, err := _redis.Expire(u.ctx, u.Key, expire).Result()
		if err != nil {
			if _logger != nil {
				_logger.FieldsWarn(logI.NewResultFields(u.ctx, nil, "延长任务运行中过期时间异常, redisKey="+u.Key+", err="+err.Error()))
			}
			return errcode.SystemError.Message("设置redis key 过期时间失败")
		}
	}
	return nil
}

// End
//
//	设置任务已结束
func (u *UniqueTask) End() {
	if len(u.Key) > 0 {
		if u.stopHeart != nil {
			close(u.stopHeart)
		}
		if err := _redis.Del(u.ctx, u.Key).Err(); err != nil {
			if _logger != nil {
				_logger.FieldsWarn(logI.NewResultFields(u.ctx, nil, "取消任务运行中状态时异常, redisKey="+u.Key+", err="+err.Error()))
			}
		}
		u.Key = ""
	}
}
*/
