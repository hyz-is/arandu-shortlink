package shortlink

import (
	"fmt"
	"time"

	"github.com/arandu-io/hesape/database/model"
)

// linksTable is declared once: the migration and the model read it from here.
const linksTable = "short_links"

// Column widths, declared once for the migration and the validation.
const (
	maxIdentifierLen = 64
	maxTypeLen       = 40
	maxCodeLen       = 16
)

// Target is what a link opens, by the application's own type and id.
type Target struct {
	Type, ID string
}

func (t Target) valid() bool {
	return t.Type != "" && len(t.Type) <= maxTypeLen && t.ID != "" && len(t.ID) <= maxIdentifierLen
}

// Link is one short link.
type Link struct {
	model.Model

	ID       string `db:"id"`
	TenantID string `db:"tenant_id"`
	// Code is what comes after the domain. A retired link keeps it, so nobody
	// else gets it.
	Code       string `db:"code"`
	TargetType string `db:"target_type"`
	TargetID   string `db:"target_id"`
	// Opens is how many times the link was opened, by what Config.Counts says.
	Opens        int        `db:"opens"`
	LastOpenedAt *time.Time `db:"last_opened_at"`
	RetiredAt    *time.Time `db:"retired_at"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
}

var linkTable = model.NewTable(model.TableSpec{
	Name: linksTable, New: func() model.Entity { return new(Link) }, ManualKey: true,
})

// arandu:begin custom

// Target is what the link opens.
func (l Link) Target() Target { return Target{Type: l.TargetType, ID: l.TargetID} }

// ErrGone is returned by Open for a link that was retired.
var ErrGone = fmt.Errorf("shortlink: the link was retired: %w", ErrNotFound)

// arandu:end custom

// ErrNotFound is returned when no link matches, and by Config.Locate when the
// target has nothing to show.
//
// It wraps model.ErrModelNotFound, so the router answers it with 404 and a
// caller can still ask for it by name with errors.Is.
var ErrNotFound = fmt.Errorf("shortlink: record not found: %w", model.ErrModelNotFound)
