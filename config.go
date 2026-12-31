package shortlink

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/arandu-io/framework/security"
)

// Config is what the application passes in.
type Config struct {
	// Tenant is the tenant the links belong to, from the application's
	// configuration. Codes are unique within it, so an application with one
	// short domain uses one tenant for every link, whoever owns the target.
	Tenant string
	// Origin is the short domain: "https://g24h.link", with no path.
	Origin string
	// Home is the complete address the bare domain opens.
	Home string
	// Locate answers the complete address of a target now, or ErrNotFound when
	// there is nothing to show. It decides what the public may see: a link is
	// opened by anybody.
	Locate func(ctx context.Context, t Target) (string, error)

	// Counts says whether an opening counts. A nil one counts every GET. It is
	// where an application leaves robots out.
	Counts func(r *http.Request) bool
	// NotFound answers a link that opens nothing, with the status it is: 404, or
	// 410 for a retired link. It writes the whole answer, which may be a
	// redirect to a page of the application that says so. A nil one is a line of
	// text.
	NotFound func(w http.ResponseWriter, r *http.Request, status int)
	Logger   *slog.Logger
	// Now is the clock.
	Now func() time.Time
}

func (c Config) withDefaults() (Config, string, error) {
	c.Origin = strings.TrimRight(strings.TrimSpace(c.Origin), "/")
	origin, err := url.Parse(c.Origin)
	if err != nil || (origin.Scheme != "https" && origin.Scheme != "http") || origin.Host == "" || origin.Path != "" || origin.RawQuery != "" || origin.User != nil {
		return c, "", fmt.Errorf("shortlink: Config.Origin is %q, which is not the address of a domain", c.Origin)
	}
	switch {
	case !security.ValidTenant(c.Tenant):
		return c, "", fmt.Errorf("shortlink: Config.Tenant is %q, which cannot be a tenant", c.Tenant)
	case !complete(c.Home):
		return c, "", fmt.Errorf("shortlink: Config.Home is %q, which is not a complete address", c.Home)
	case c.Locate == nil:
		return c, "", errors.New("shortlink: Config.Locate is required: it answers where a target is")
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	return c, strings.ToLower(origin.Hostname()), nil
}

// complete reports whether an address is absolute and of the web, the only kind
// a link leads to.
func complete(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}
