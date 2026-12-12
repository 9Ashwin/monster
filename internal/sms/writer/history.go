package writer

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/sms/model"
)

// WriterHistory adds a new history record in the datastore.
func (l *Writer) WriterHistory(ctx context.Context, history *model.HistoryM) error {
	if err := l.historyStore.Create(ctx, history); err != nil {
		return fmt.Errorf("writer: create history: %w", err)
	}
	return nil
}
