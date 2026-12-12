package template

import (
	"context"
	"fmt"
)

// Delete deletes a template from the database and from the send-path cache.
func (t *templateBiz) Delete(ctx context.Context, id int64) error {
	templateM, err := t.ds.Templates().Fetch(ctx, map[string]any{"id": id})
	if err != nil {
		return fmt.Errorf("template: fetch %d: %w", id, err)
	}

	if err := t.ds.Templates().Delete(ctx, map[string]any{"id": id}); err != nil {
		return err
	}

	t.invalidate(ctx, templateM.TemplateCode)
	return nil
}
