package shortlink

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arandu-io/framework/data"
	"github.com/arandu-io/framework/security"
	hdatabase "github.com/arandu-io/hesape/database"
)

// Service orchestrates the use cases. It is the only owner of the database
// handle.
type Service struct {
	db   *data.DB
	cfg  Config
	host string
}

func (s *Service) now() time.Time { return s.cfg.Now().UTC() }

// URL is the complete address of a link, and empty for a nil or a retired one.
func (s *Service) URL(l *Link) string {
	if l == nil || l.RetiredAt != nil {
		return ""
	}
	return s.cfg.Origin + "/" + l.Code
}

// Issue gives a target its short link, and answers the one it has when it has
// one: a link never changes, because it may be printed.
//
// Call it outside a transaction: the code the database refuses, because another
// call drew it at the same moment, is drawn again.
func (s *Service) Issue(ctx context.Context, g security.Grant, t Target) (*Link, error) {
	if err := g.Check(ActionIssue); err != nil {
		return nil, err
	}
	if !t.valid() {
		return nil, fmt.Errorf("shortlink: %q %q cannot be a target", t.Type, t.ID)
	}
	for i := range draws {
		row, err := s.find(ctx, g, t)
		if err != nil {
			return nil, err
		}
		if row != nil {
			if row.RetiredAt != nil {
				return nil, ErrGone
			}
			return row, nil
		}
		if row, err = Links(s.db).New(); err != nil {
			return nil, err
		}
		if row.ID, err = data.NewID(); err != nil {
			return nil, err
		}
		if row.Code, err = newCode(CodeLen + i/drawsPerLen); err != nil {
			return nil, err
		}
		now := s.now()
		row.TenantID = data.Tenant(g)
		row.TargetType, row.TargetID, row.CreatedAt, row.UpdatedAt = t.Type, t.ID, now, now
		_, err = row.Save(ctx, g)
		if errors.Is(err, hdatabase.ErrUniqueViolation) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return row, nil
	}
	return nil, errors.New("shortlink: no free code was drawn")
}

// Find answers the link of a target, or ErrNotFound when it has none or the one
// it had was retired.
func (s *Service) Find(ctx context.Context, t Target) (*Link, error) {
	//arandu:system-grant a short link is public; the tenant is Config.Tenant
	g := security.SystemGrant(ActionOpen, s.cfg.Tenant)
	row, err := s.find(ctx, g, t)
	if err != nil {
		return nil, err
	}
	if row == nil || row.RetiredAt != nil {
		return nil, ErrNotFound
	}
	return row, nil
}

func (s *Service) find(ctx context.Context, g security.Grant, t Target) (*Link, error) {
	return Links(s.db).Where("target_type", "=", t.Type).Where("target_id", "=", t.ID).First(ctx, g)
}

// Open answers the address a code leads to now, and counts the opening when
// count is true. The error is ErrGone for a retired link and ErrNotFound for a
// code nobody has or a target with nothing to show.
func (s *Service) Open(ctx context.Context, code string, count bool) (string, error) {
	//arandu:system-grant a short link is opened by anybody; the tenant is Config.Tenant and Config.Locate says what may be shown
	g := security.SystemGrant(ActionOpen, s.cfg.Tenant)
	if code = clean(code); code == "" {
		return "", ErrNotFound
	}
	row, err := Links(s.db).Where("code", "=", code).First(ctx, g)
	switch {
	case err != nil:
		return "", err
	case row == nil:
		return "", ErrNotFound
	case row.RetiredAt != nil:
		return "", ErrGone
	}
	address, err := s.cfg.Locate(ctx, row.Target())
	if err != nil {
		return "", err
	}
	if !complete(address) {
		return "", fmt.Errorf("shortlink: Config.Locate answered %q, which is not a complete address", address)
	}
	if count {
		// The number is a convenience, and the person is waiting for the page.
		if _, err := Links(s.db).WhereKey(row.ID).Increment(ctx, g, "opens", 1, map[string]any{"last_opened_at": s.now()}); err != nil {
			s.cfg.Logger.WarnContext(ctx, "shortlink: an opening was not counted", "link", row.ID, "error", err)
		}
	}
	return address, nil
}

// Retire ends the link of a target that is being erased. Its code is given to
// nobody else, so an old printed link never opens a stranger's page. A target
// with no link is left as it is.
func (s *Service) Retire(ctx context.Context, g security.Grant, t Target) error {
	if err := g.Check(ActionRetire); err != nil {
		return err
	}
	row, err := s.find(ctx, g, t)
	if err != nil || row == nil || row.RetiredAt != nil {
		return err
	}
	now := s.now()
	row.RetiredAt, row.UpdatedAt = &now, now
	_, err = row.Save(ctx, g)
	return err
}
