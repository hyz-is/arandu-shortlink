// Package shortlink is an Arandu module: one short address for each thing an
// application shows, on a domain kept for it, such as
// https://g24h.link/k7m2p for a page whose own address is long.
//
// A short link names what it opens and not where that is. The application says
// the current address each time a link is opened, so a printed link goes on
// working after the page moves. A code that was given out is never given to
// anything else.
//
// The files are laid out by role:
//
//	module.go     -> the contract with the framework
//	config.go     -> what the application passes in
//	model.go      -> the entity and its own rules
//	policy.go     -> the actions
//	service.go    -> giving, finding, opening and retiring a link
//	code.go       -> what comes after the domain
//	http.go       -> the short domain
//	migrations.go -> the schema
package shortlink

import (
	"errors"

	"github.com/arandu-io/framework/data"
	"github.com/arandu-io/framework/foundation"
	fhttp "github.com/arandu-io/framework/http"
)

// Module is what the application registers.
type Module struct{ service *Service }

var (
	_ foundation.Module     = (*Module)(nil)
	_ foundation.Migratable = (*Module)(nil)
)

// New builds the module over the application's database handle, and refuses a
// configuration that cannot work.
func New(cfg Config, db *data.DB) (*Module, error) {
	cfg, host, err := cfg.withDefaults()
	if err != nil {
		return nil, err
	}
	if db == nil {
		return nil, errors.New("shortlink: a database handle is required")
	}
	return &Module{service: &Service{db: db, cfg: cfg, host: host}}, nil
}

// Name is the module's name.
func (*Module) Name() string { return "shortlink" }

// Routes registers nothing: the short domain is answered by
// Service.Middleware, before the application's router.
func (*Module) Routes(*fhttp.Router) {}

// Service is the use cases.
func (m *Module) Service() *Service { return m.service }
