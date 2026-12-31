package shortlink

import (
	"context"

	"github.com/arandu-io/framework/foundation"
	"github.com/arandu-io/hesape/database/migrations"
	"github.com/arandu-io/hesape/database/schema"
)

// Migrations declares the schema this module owns.
func (m *Module) Migrations() []foundation.Migration {
	return []foundation.Migration{createShortLinks{}}
}

var _ migrations.ReversibleMigration = createShortLinks{}

// createShortLinks is the table this module owns and the indexes its statements
// read by.
type createShortLinks struct{ migrations.BaseMigration }

// GetName is the migration's identity, and it carries the order. It is fixed
// once the package is published.
func (createShortLinks) GetName() string { return "20261231_0001_create_short_links" }

// Up creates the table.
func (createShortLinks) Up(ctx context.Context, conn migrations.Connection) error {
	return conn.Schema().Create(ctx, linksTable, func(table *schema.Blueprint) {
		table.String("id", maxIdentifierLen).Primary()
		table.String("tenant_id")
		table.String("code", maxCodeLen)
		table.String("target_type", maxTypeLen)
		table.String("target_id", maxIdentifierLen)
		table.Integer("opens").Default(0)
		table.Timestamp("last_opened_at").Nullable()
		table.Timestamp("retired_at").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Unique([]string{"tenant_id", "code"}, "short_links_code_unique")
		table.Unique([]string{"tenant_id", "target_type", "target_id"}, "short_links_target_unique")
	})
}

// Down drops the table, which takes its indexes with it.
func (createShortLinks) Down(ctx context.Context, conn migrations.Connection) error {
	return conn.Schema().DropIfExists(ctx, linksTable)
}
