package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTicketsTable(ctx context.Context) error {
	return schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").References("users").CascadeOnDelete()
		table.ForeignID("agent_id").Nullable().References("users").NullOnDelete()
		table.String("subject")
		table.Enum("status", "open", "waiting_customer", "escalated", "closed").Default("open")
		table.Timestamp("last_customer_msg_at")
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()

		table.Index("status", "last_customer_msg_at")
		table.Index("customer_id")
	})
}
