package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("comment_id").Constrained().CascadeOnDelete()
		table.String("path")
		table.String("original_name")
		table.String("mime")
		table.BigInteger("size")
		table.Timestamps()

		table.Index("comment_id")
	})
}
