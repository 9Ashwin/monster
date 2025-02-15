// Package historyclean is a watcher implement used to delete expired record from the database.
package historyclean

import (
	"context"
	"github.com/ashwinyue/monster/internal/nightwatch/watcher"
	"github.com/ashwinyue/monster/internal/pkg/client/store"
	"github.com/ashwinyue/monster/pkg/log"
	"time"
)

var _ watcher.Watcher = (*historiesCleanWatcher)(nil)

// watcher implement.
type historiesCleanWatcher struct {
	store store.Interface
}

// todo 这里可以放到具体项目里，然后all导入具体项目的包
// 但是这样会导致实现接口的项目没有统一管理，也没有可以查看配置的地方，可能有问题

// 如何都放在定时任务的项目，则会导致多人开发同一个系统，并且需要引用其他项目的代码，只有存储层是不够的，可能会导致业务逻辑重复，或者还需要引入Redis，grpc等配置

func (w *historiesCleanWatcher) Spec() string {
	return watcher.EveryDay
}

// Run runs the watcher.
func (w *historiesCleanWatcher) Run() {
	_, histories, err := w.store.Sms().Histories().List(context.Background())
	if err != nil {
		log.Errorw(err, "Failed to list secrets")
		return
	}

	for _, history := range histories {
		// Check if the history is older than one year
		// deletes all records that are older than one year.
		if history.CreatedAt.Unix() < time.Now().AddDate(-1, 0, 0).Unix() {
			filter := map[string]any{"id": history.ID}
			err := w.store.Sms().Histories().Delete(context.TODO(), filter)
			if err != nil {
				log.Warnw("Failed to delete secret from database", "userID", history.ID, "name", "secret.Name")
				continue
			}
			log.Infow("Successfully deleted secret from database", "userID", history.ID, "name", "secret.Name")
		}
	}
}

// SetAggregateConfig initializes the watcher for later execution.
func (w *historiesCleanWatcher) SetAggregateConfig(ctx context.Context, config *watcher.Config) error {
	w.store = config.Store
	return nil
}

func init() {
	watcher.Register("historyclean", &historiesCleanWatcher{})
}
