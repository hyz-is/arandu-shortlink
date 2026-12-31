package feature_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arandu-io/framework/data"
	"github.com/arandu-io/framework/security"
	hedatabase "github.com/arandu-io/hesape/database"
	sqliteconnector "github.com/arandu-io/hesape/database/connectors/sqlite"

	shortlink "github.com/hyz-is/arandu-shortlink"
)

const (
	dsn   = "?_txlock=immediate&_pragma=journal_mode(WAL)&_pragma=busy_timeout(20000)"
	realm = "guide"
)

var (
	ctx    = context.Background()
	issue  = security.SystemGrant(shortlink.ActionIssue, realm)
	retire = security.SystemGrant(shortlink.ActionRetire, realm)
	ze     = shortlink.Target{Type: "business", ID: "ze"}
)

type world struct {
	t     *testing.T
	links *shortlink.Service
	// pages is where each target is now.
	pages map[shortlink.Target]string
}

func config(w *world) shortlink.Config {
	return shortlink.Config{
		Tenant: realm, Origin: "https://g.example", Home: "https://guide.example/",
		Locate: func(_ context.Context, t shortlink.Target) (string, error) {
			if page := w.pages[t]; page != "" {
				return page, nil
			}
			return "", shortlink.ErrNotFound
		},
		Counts: func(r *http.Request) bool { return !strings.Contains(r.UserAgent(), "bot") },
		NotFound: func(w http.ResponseWriter, _ *http.Request, status int) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "<h1>Nothing here</h1>")
		},
		Now: func() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) },
	}
}

func install(t *testing.T) *world {
	t.Helper()
	path := filepath.Join(t.TempDir(), "links.sqlite")
	db, err := sql.Open(sqliteconnector.SQLiteConnector{}.DriverName(), "file:"+path+dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	w := &world{t: t, pages: map[shortlink.Target]string{ze: "https://guide.example/guarulhos/pizzaria-do-ze"}}
	module, err := shortlink.New(config(w), data.Wrap(db, data.DialectSQLite))
	if err != nil {
		t.Fatal(err)
	}
	conn := hedatabase.NewConnection(db, path, "", map[string]any{"driver": string(hedatabase.DialectSQLite), "name": "shortlink-test"})
	for _, m := range module.Migrations() {
		if err := m.Up(ctx, hedatabase.ForMigrations(conn)); err != nil {
			t.Fatal(err)
		}
	}
	w.links = module.Service()
	return w
}

func (w *world) give(target shortlink.Target) *shortlink.Link {
	w.t.Helper()
	l, err := w.links.Issue(ctx, issue, target)
	if err != nil {
		w.t.Fatal(err)
	}
	return l
}

// get asks the short domain, with the application behind it.
func (w *world) get(method, address, agent string) *http.Response {
	w.t.Helper()
	app := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	r := httptest.NewRequest(method, address, nil)
	r.Header.Set("User-Agent", agent)
	rec := httptest.NewRecorder()
	w.links.Middleware(app).ServeHTTP(rec, r)
	return rec.Result()
}

func (w *world) opens(target shortlink.Target) int {
	w.t.Helper()
	l, err := w.links.Find(ctx, target)
	if err != nil {
		w.t.Fatal(err)
	}
	return l.Opens
}

func TestALinkIsShortAndNeverChanges(t *testing.T) {
	w := install(t)
	first := w.give(ze)
	if !regexp.MustCompile(`^https://g\.example/[bcdfghjkmnpqrstvwxz2-9]{5}$`).MatchString(w.links.URL(first)) {
		t.Fatalf("URL = %q", w.links.URL(first))
	}
	if again := w.give(ze); again.Code != first.Code {
		t.Errorf("the link changed from %q to %q", first.Code, again.Code)
	}
}

func TestTwoAtTheSameMomentGetTwoCodes(t *testing.T) {
	w := install(t)
	var wait sync.WaitGroup
	codes := make([]string, 8)
	for i := range codes {
		wait.Go(func() {
			l, err := w.links.Issue(ctx, issue, shortlink.Target{Type: "business", ID: string(rune('a' + i))})
			if err != nil {
				t.Error(err)
				return
			}
			codes[i] = l.Code
		})
	}
	wait.Wait()
	seen := map[string]bool{}
	for _, c := range codes {
		if c == "" || seen[c] {
			t.Fatalf("codes = %v", codes)
		}
		seen[c] = true
	}
}

func TestTheShortDomainLeadsToThePage(t *testing.T) {
	w := install(t)
	code := w.give(ze).Code
	const page = "https://guide.example/guarulhos/pizzaria-do-ze"
	for address, want := range map[string]string{
		"https://g.example/" + code:                            page,
		"https://www.g.example/" + strings.ToUpper(code) + "/": page,
		"https://g.example/" + code + "?utm_source=i":          page + "?utm_source=i",
		"https://g.example/":                                   "https://guide.example/",
	} {
		res := w.get(http.MethodGet, address, "phone")
		if res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != want {
			t.Errorf("%s = %d %q, want 301 %q", address, res.StatusCode, res.Header.Get("Location"), want)
		}
		if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "max-age=90") {
			t.Errorf("%s is kept for %q", address, got)
		}
	}
	// The page moves and the printed link goes with it.
	w.pages[ze] = "https://guide.example/santos/pizzaria-do-ze"
	if got := w.get(http.MethodGet, "https://g.example/"+code, "phone").Header.Get("Location"); got != w.pages[ze] {
		t.Errorf("after the move the link leads to %q", got)
	}
	if got := w.get(http.MethodGet, "https://guide.example/"+code, "phone").StatusCode; got != http.StatusTeapot {
		t.Errorf("another host answered %d and not the application", got)
	}
	if got := w.get(http.MethodPost, "https://g.example/"+code, "phone").StatusCode; got != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d", got)
	}
	if got := w.get(http.MethodGet, "https://g.example/robots.txt", "bot").StatusCode; got != http.StatusOK {
		t.Errorf("robots.txt = %d", got)
	}
}

func TestOnlyPeopleAreCounted(t *testing.T) {
	w := install(t)
	code := w.give(ze).Code
	w.get(http.MethodGet, "https://g.example/"+code, "phone")
	w.get(http.MethodGet, "https://g.example/"+code, "a bot")
	w.get(http.MethodHead, "https://g.example/"+code, "phone")
	if got := w.opens(ze); got != 1 {
		t.Fatalf("opens = %d, want 1", got)
	}
}

func TestWhatOpensNothingIsNotFound(t *testing.T) {
	w := install(t)
	hidden := shortlink.Target{Type: "business", ID: "hidden"}
	code := w.give(hidden).Code
	for _, path := range []string{"/nobody", "/" + code, "/a/b", "/%7Eabc", "/../etc/passwd", "/" + strings.Repeat("a", 300)} {
		res := w.get(http.MethodGet, "https://g.example"+path, "phone")
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "Nothing here") || res.Header.Get("X-Robots-Tag") != "noindex" {
			t.Errorf("%s = %d %q", path, res.StatusCode, body)
		}
	}
}

func TestARetiredLinkIsGone(t *testing.T) {
	w := install(t)
	code := w.give(ze).Code
	for range 2 {
		if err := w.links.Retire(ctx, retire, ze); err != nil {
			t.Fatal(err)
		}
	}
	if got := w.get(http.MethodGet, "https://g.example/"+code, "phone").StatusCode; got != http.StatusGone {
		t.Errorf("a retired link = %d, want 410", got)
	}
	if _, err := w.links.Find(ctx, ze); !errors.Is(err, shortlink.ErrNotFound) {
		t.Errorf("Find = %v", err)
	}
	if _, err := w.links.Issue(ctx, issue, ze); !errors.Is(err, shortlink.ErrGone) {
		t.Errorf("Issue on a retired target = %v", err)
	}
}

func TestTheGrantOfTheActIsAskedFor(t *testing.T) {
	w := install(t)
	if _, err := w.links.Issue(ctx, retire, ze); err == nil {
		t.Error("Issue took the Grant of another action")
	}
	if err := w.links.Retire(ctx, issue, ze); err == nil {
		t.Error("Retire took the Grant of another action")
	}
	if _, err := w.links.Issue(ctx, issue, shortlink.Target{Type: "business"}); err == nil {
		t.Error("a target with no id got a link")
	}
}

func TestAConfigurationThatCannotWorkIsRefused(t *testing.T) {
	w := &world{t: t}
	for name, change := range map[string]func(*shortlink.Config){
		"origin with a path":    func(c *shortlink.Config) { c.Origin = "https://g.example/x" },
		"origin with no scheme": func(c *shortlink.Config) { c.Origin = "g.example" },
		"no home":               func(c *shortlink.Config) { c.Home = "/" },
		"no tenant":             func(c *shortlink.Config) { c.Tenant = "" },
		"no locate":             func(c *shortlink.Config) { c.Locate = nil },
	} {
		cfg := config(w)
		change(&cfg)
		if _, err := shortlink.New(cfg, nil); err == nil || strings.Contains(err.Error(), "database") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
