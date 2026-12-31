package shortlink

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// keptFor is how long a browser may keep where a link leads. It is short
// because the page may move, and every opening after it counts again.
const keptFor = "private, max-age=90"

// Middleware answers every request made to the short domain, with or without
// www, and passes any other on. Put it before the router, after whatever reads
// the visitor's address from a proxy.
func (s *Service) Middleware(next http.Handler) http.Handler {
	short := s.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if strings.TrimPrefix(strings.TrimSuffix(host, "."), "www.") == s.host {
			short.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Handler answers the short domain: a link goes to its page, the bare domain to
// Config.Home, and everything else is not found. A query is carried to the
// page, so the marks of a campaign arrive.
func (s *Service) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/", "":
			s.lead(w, r, s.cfg.Home)
			return
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		count := r.Method == http.MethodGet && (s.cfg.Counts == nil || s.cfg.Counts(r))
		address, err := s.Open(r.Context(), strings.TrimPrefix(r.URL.Path, "/"), count)
		switch {
		case err == nil:
			s.lead(w, r, address)
		case errors.Is(err, ErrGone):
			s.refuse(w, r, http.StatusGone)
		case errors.Is(err, ErrNotFound):
			s.refuse(w, r, http.StatusNotFound)
		default:
			s.cfg.Logger.ErrorContext(r.Context(), "shortlink: a link could not be opened", "error", err)
			s.refuse(w, r, http.StatusServiceUnavailable)
		}
	})
}

func (s *Service) lead(w http.ResponseWriter, r *http.Request, address string) {
	if r.URL.RawQuery != "" {
		if u, err := url.Parse(address); err == nil {
			if u.RawQuery != "" {
				u.RawQuery += "&"
			}
			u.RawQuery += r.URL.RawQuery
			address = u.String()
		}
	}
	w.Header().Set("Cache-Control", keptFor)
	http.Redirect(w, r, address, http.StatusMovedPermanently)
}

func (s *Service) refuse(w http.ResponseWriter, r *http.Request, status int) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex")
	if s.cfg.NotFound != nil && status != http.StatusServiceUnavailable {
		s.cfg.NotFound(w, r, status)
		return
	}
	h.Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(http.StatusText(status) + "\n"))
}
