---
name: shortlink-package
description: Install and wire github.com/hyz-is/arandu-shortlink into an Arandu application. Use when the request is to "shorten a link", "short link", "link for the bio", "link to share", "own short domain", "count how many opened the link", or "the short link answers 404".
license: MIT
metadata:
  audience: app
---

# Short links in an application

1. `go get github.com/hyz-is/arandu-shortlink`.
2. Build it in a provider with `shortlink.New(shortlink.Config{...}, db)` and list
   it in `WithProviders(...)` in `bootstrap/app.go`. `Config.Locate` answers the
   complete address of a target now, and `shortlink.ErrNotFound` for one the
   public may not see.
3. Put `Service().Middleware` before the router, and point the short domain at the
   application.
4. `aru migrate`.
5. Give the link where the page goes on the air, after the application's own
   policy allowed it and outside the transaction: `Issue` with the Grant of
   `shortlink.ActionIssue`.
6. Show `URL(link)` in the share button and the copy button. Search engines keep
   the page's own address: the canonical, the sitemap and the structured data
   never carry the short one.
7. End it where the page is erased: `Retire` with the Grant of
   `shortlink.ActionRetire`. A paused page keeps its link.
