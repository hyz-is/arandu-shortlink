<p align="center">
  <img src=".github/logo.svg" alt="Arandu" width="180">
</p>

# Short link

One short address for each thing an application shows, on a domain kept for it:
`https://g24h.link/k7m2p` for a page whose own address is too long for a
profile or a printed card.

- **Five drawn characters**, with no vowel, so none spells a word, and none that
  is read for another.
- **The link follows the page.** It names what it opens, and the application says
  where that is each time. A page that moves keeps its printed links.
- **A code is given once.** When a page is erased its link answers 410 and nobody
  else receives the code.
- **Openings are counted** in one number and one date. Nothing about the visitor
  is stored.

The package has no screens and no routes: the application shows the link where
it has a share button, and the short domain is answered by a middleware.

## Install

```bash
go get github.com/hyz-is/arandu-shortlink
```

## Wire it

Build the module where the application builds its others, and register it in
`bootstrap/app.go` with `WithProviders(...)`:

```go
module, err := shortlink.New(shortlink.Config{
	Tenant: cfg.Auth.Tenant,
	Origin: "https://g24h.link",
	Home:   "https://guia24h.com/",
	// Where a target is now, or shortlink.ErrNotFound when the public may not
	// see it.
	Locate: func(ctx context.Context, t shortlink.Target) (string, error) {
		return pages.AddressOf(ctx, t.ID)
	},
	Counts: func(r *http.Request) bool { return !robots.Is(r.UserAgent()) },
}, db)
```

Create the table once with `aru migrate`.

Put `module.Service().Middleware` before the router. It answers the short domain,
with or without `www`, and passes every other host on. Then point the domain at
the application.

## Use it

```go
page := shortlink.Target{Type: "business", ID: business.ID}

// After the application's policy allowed the page to go on the air:
link, err := links.Issue(ctx, security.SystemGrant(shortlink.ActionIssue, tenant), page)

// Anywhere the page is shared:
link, err := links.Find(ctx, page)
address := links.URL(link) // https://g24h.link/k7m2p
link.Opens                 // how many times it was opened

// When the page is erased for good:
err := links.Retire(ctx, security.SystemGrant(shortlink.ActionRetire, tenant), page)
```

`Issue` may be repeated: a target that has a link keeps it. Call it outside a
transaction.

A link answers 301, kept by a browser for 90 seconds, with the query it was
opened with. A link that opens nothing answers 404 with `Config.NotFound`.

## Security

A link is public and leads only where `Config.Locate` says, so the short domain
never redirects to an address a visitor chose. `Issue` and `Retire` ask for the
Grant of their own action, which the application makes after its own decision.
See [SECURITY.md](SECURITY.md).

## Licence

MIT. See [LICENSE.md](LICENSE.md).
