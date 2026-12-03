package sluggable_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/spatie/laravel-sluggable-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

type Post struct {
	ID        int64                    `json:"id"`
	Title     string                   `json:"title"`
	Slug      *string                  `json:"slug"`
	TenantID  int64                    `json:"tenant_id"`
	DeletedAt *string                  `json:"deleted_at"`
	Options   *sluggable.Options[Post] `json:"-" db:"-"`
}

func (Post) TableName() string { return "posts" }
func (p *Post) SlugOptions() sluggable.Options[Post] {
	if p.Options != nil {
		return *p.Options
	}
	o := sluggable.DefaultOptions[Post]("title")
	o.SelfHealing = true
	return o
}
func (p *Post) Creating(ctx context.Context) error { return sluggable.Creating(ctx, p) }
func (p *Post) Updating(ctx context.Context, values db.Values) error {
	return sluggable.Updating(ctx, p, values)
}

type Article struct {
	ID       string                      `json:"id" db:",ulid"`
	Title    db.JSON[map[string]string]  `json:"title"`
	Slug     db.JSON[map[string]string]  `json:"slug"`
	TenantID int64                       `json:"tenant_id"`
	Options  *sluggable.Options[Article] `json:"-" db:"-"`
}

func (Article) TableName() string { return "articles" }
func (p *Article) SlugOptions() sluggable.Options[Article] {
	if p.Options != nil {
		return *p.Options
	}
	o := sluggable.DefaultOptions[Article]("title")
	o.Translatable = true
	o.SelfHealing = true
	return o
}
func (p *Article) Creating(ctx context.Context) error { return sluggable.Creating(ctx, p) }
func (p *Article) Updating(ctx context.Context, values db.Values) error {
	return sluggable.Updating(ctx, p, values)
}

func newApp(t testing.TB, pkg laravel.Package) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg}, Drivers: []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "create_test_tables", Run: func(ctx context.Context) error {
			if err := schema.Create(ctx, "posts", func(b *schema.Blueprint) {
				b.ID()
				b.String("title")
				b.String("slug").Nullable()
				b.BigInteger("tenant_id")
				b.String("deleted_at").Nullable()
			}); err != nil {
				return err
			}
			return schema.Create(ctx, "articles", func(b *schema.Blueprint) {
				b.String("id").Primary()
				b.JSON("title")
				b.JSON("slug")
				b.BigInteger("tenant_id")
			})
		}}},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/posts/{post}", func(r *web.Request) *web.Response {
				found, err := sluggable.ResolveRoute(r, model.Query[Post]().Where("tenant_id", "=", 7).WhereNull("deleted_at"), r.PathValue("post"))
				var stale *sluggable.StaleURL
				if errors.As(err, &stale) {
					return sluggable.From(r).Redirect(r, stale)
				}
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(found.Title)
			})
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func slug(t testing.TB, p Post, want string) {
	t.Helper()
	if p.Slug == nil || *p.Slug != want {
		t.Fatalf("slug = %v, want %q", p.Slug, want)
	}
}
func text(s string) *string { return &s }

func TestNativeModelLifecycleAndManualSlugs(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	p := Post{Title: "Hello world", TenantID: 7}
	must(t, model.Create(ctx, &p))
	slug(t, p, "hello-world")
	other := Post{Title: "Hello world", TenantID: 8, DeletedAt: text("deleted")}
	must(t, model.Create(ctx, &other))
	slug(t, other, "hello-world-1")
	must(t, model.Update(ctx, &p, db.Values{"title": "Hello universe"}))
	slug(t, p, "hello-universe")
	p.Title = "Saved title"
	must(t, model.Save(ctx, &p))
	slug(t, p, "saved-title")
	must(t, model.Update(ctx, &p, db.Values{"slug": text("0")}))
	slug(t, p, "0")
	p.Slug = text("hello-world-1")
	must(t, model.Save(ctx, &p))
	slug(t, p, "hello-world-1-1")
	s, err := sluggable.For(ctx, &Post{})
	must(t, err)
	found, err := s.FindBySlug(ctx, model.Query[Post]().Where("tenant_id", "=", 7), "hello-world-1-1")
	must(t, err)
	if found.ID != p.ID {
		t.Fatal("lookup used a different model")
	}
	_, err = s.FindBySlug(ctx, model.Query[Post]().Where("tenant_id", "=", 8), "hello-world-1-1")
	var missing *db.NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("scope escaped: %v", err)
	}
}

func TestOptionsAndSuffixBoundaries(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	for _, test := range []struct {
		name        string
		configure   func(*sluggable.Options[Post])
		title, want string
	}{
		{"german", func(o *sluggable.Options[Post]) { o.Language = "de" }, "Güte nacht", "guete-nacht"},
		{"multibyte limit", func(o *sluggable.Options[Post]) { o.MaxLength = 2 }, "là more", "la"},
		{"empty source", func(o *sluggable.Options[Post]) {}, "", "-1"},
		{"first suffix", func(o *sluggable.Options[Post]) { o.StartSuffixFrom = 3; o.SuffixOnFirstOccurrence = true }, "First", "first-3"},
		{"custom suffix", func(o *sluggable.Options[Post]) {
			o.SuffixOnFirstOccurrence = true
			o.Suffix = func(_ string, i int) string { return fmt.Sprintf("x%d", i) }
		}, "Custom", "custom-x0"},
		{"callback", func(o *sluggable.Options[Post]) {
			o.Source = func(p *Post, _ string) (string, error) { return fmt.Sprintf("%d %s", p.TenantID, p.Title), nil }
		}, "Source", "7-source"},
		{"multiple columns", func(o *sluggable.Options[Post]) { o.From = []string{"tenant_id", "title"} }, "Names", "7-names"},
	} {
		t.Run(test.name, func(t *testing.T) {
			o := sluggable.DefaultOptions[Post]("title")
			test.configure(&o)
			p := Post{Title: test.title, TenantID: 7, Options: &o}
			must(t, model.Create(ctx, &p))
			slug(t, p, test.want)
		})
	}
	o := sluggable.DefaultOptions[Post]("title")
	o.Separator = "_"
	for _, want := range []string{"wild_card", "wild_card_1", "wild_card_2"} {
		p := Post{Title: "Wild card", Options: &o}
		must(t, model.Create(ctx, &p))
		slug(t, p, want)
	}
	o.Separator = "-"
	for _, value := range []string{"gap", "gap-01", "gap-2"} {
		p := Post{Title: "Ignored", Slug: text(value)}
		must(t, model.Create(ctx, &p))
	}
	p := Post{Title: "Gap"}
	must(t, model.Create(ctx, &p))
	slug(t, p, "gap-1")
	must(t, model.Delete(ctx, &p))
	p = Post{Title: "Gap"}
	must(t, model.Create(ctx, &p))
	slug(t, p, "gap-1")
	o.Scope = func(q *model.Builder[Post], p *Post) *model.Builder[Post] {
		return q.Where("tenant_id", "=", p.TenantID)
	}
	for _, tenant := range []int64{1, 2} {
		p := Post{Title: "Tenant title", TenantID: tenant, Options: &o}
		must(t, model.Create(ctx, &p))
		slug(t, p, "tenant-title")
	}
}

func TestGenerationControlsAndFailures(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	for _, control := range []string{"create", "skip", "overwrite"} {
		o := sluggable.DefaultOptions[Post]("title")
		o.DisableOnCreate = control == "create"
		o.SkipWhen = func(*Post) bool { return control == "skip" }
		o.PreventOverwrite = control == "overwrite"
		p := Post{Title: "Generate", Options: &o}
		if control == "overwrite" {
			p.Slug = text("")
		}
		must(t, model.Create(ctx, &p))
		if control != "overwrite" && p.Slug != nil {
			t.Fatal("generation was not skipped")
		}
		must(t, sluggable.Generate(ctx, &p))
		slug(t, p, "generate")
	}
	o := sluggable.DefaultOptions[Post]("title")
	o.DisableOnUpdate = true
	o.AllowDuplicates = true
	p := Post{Title: "Fixed", Options: &o}
	must(t, model.Create(ctx, &p))
	must(t, model.Update(ctx, &p, db.Values{"title": "Changed"}))
	slug(t, p, "fixed")
	q := Post{Title: "Fixed", Options: &o}
	must(t, model.Create(ctx, &q))
	slug(t, q, "fixed")
	for _, configure := range []func(*sluggable.Options[Post]){
		func(o *sluggable.Options[Post]) { o.MaxLength = 0 }, func(o *sluggable.Options[Post]) { o.From = nil }, func(o *sluggable.Options[Post]) { o.To = "" },
	} {
		bad := sluggable.DefaultOptions[Post]("title")
		configure(&bad)
		if err := sluggable.Generate(ctx, &Post{}, bad); !errors.Is(err, sluggable.ErrInvalidOptions) {
			t.Fatalf("invalid options: %v", err)
		}
	}
	if _, err := sluggable.For[Post](ctx, nil); !errors.Is(err, sluggable.ErrInvalidOptions) {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := sluggable.Generate(cancelled, &Post{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	want := errors.New("source unavailable")
	o.Source = func(*Post, string) (string, error) { return "", want }
	p = Post{Title: "Failure", Options: &o}
	if err := model.Create(ctx, &p); !errors.Is(err, want) {
		t.Fatal(err)
	}
	c.AssertDatabaseMissing("posts", db.Values{"title": "Failure"})
	_, err := sluggable.For(ctx, &Post{})
	must(t, err)
}

func TestTranslatedSlugsAndStringPrimaryKeys(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	p := Article{Title: db.JSON[map[string]string]{V: map[string]string{"en": "Hello world", "nl": "Hallo wereld"}}}
	must(t, model.Create(ctx, &p))
	if p.Slug.V["en"] != "hello-world" || p.Slug.V["nl"] != "hallo-wereld" || p.ID == "" {
		t.Fatalf("%+v", p)
	}
	q := Article{Title: p.Title}
	must(t, model.Create(ctx, &q))
	if q.Slug.V["en"] != "hello-world-1" || q.Slug.V["nl"] != "hallo-wereld-1" {
		t.Fatal(q.Slug)
	}
	must(t, model.Update(ctx, &p, db.Values{"title": db.JSON[map[string]string]{V: map[string]string{"en": "New title", "nl": "Hallo wereld"}}}))
	if p.Slug.V["en"] != "new-title" || p.Slug.V["nl"] != "hallo-wereld" {
		t.Fatal(p.Slug)
	}
	o := p.SlugOptions()
	o.PreventOverwrite = true
	p.Options = &o
	must(t, model.Update(ctx, &p, db.Values{"title": db.JSON[map[string]string]{V: map[string]string{"en": "Forced", "nl": "Hallo wereld", "fr": "Bonjour"}}}))
	if p.Slug.V["en"] != "new-title" || p.Slug.V["fr"] != "bonjour" {
		t.Fatal(p.Slug)
	}
	must(t, sluggable.Generate(ctx, &p))
	if p.Slug.V["en"] != "new-title" {
		t.Fatal(p.Slug)
	}
	q.Options = &o
	q.Title.V["en"] = "Forced before saving"
	must(t, sluggable.Generate(ctx, &q))
	if q.Slug.V["en"] != "forced-before-saving" {
		t.Fatal(q.Slug)
	}
	key, err := sluggable.RouteKey(ctx, &p, "nl")
	must(t, err)
	if key != "hallo-wereld-"+p.ID {
		t.Fatal(key)
	}
	if o.Locale != "en" {
		t.Fatal("locale mutated")
	}
	o.Locale = "de"
	o.FallbackLocale = "nl"
	found, err := sluggable.FindBySlug[Article](ctx, "hallo-wereld", o)
	must(t, err)
	if found.ID != p.ID {
		t.Fatal(found.ID)
	}
}

func TestOneCallLookups(t *testing.T) {
	ctx := newApp(t, sluggable.New()).Context()
	p := Post{Title: "Hello World"}
	must(t, model.Create(ctx, &p))
	found, err := sluggable.FindBySlug[Post](ctx, "hello-world")
	must(t, err)
	if found.ID != p.ID {
		t.Fatal(found.ID)
	}
	key, err := sluggable.RouteKey(ctx, &p)
	must(t, err)
	if key != fmt.Sprintf("hello-world-%d", p.ID) {
		t.Fatal(key)
	}
	_, err = sluggable.FindBySlug[Post](ctx, "missing")
	if !db.IsNotFound(err) {
		t.Fatal(err)
	}
	invalid := sluggable.Options[Post]{}
	_, err = sluggable.FindBySlug[Post](ctx, "hello-world", invalid)
	if !errors.Is(err, sluggable.ErrInvalidOptions) {
		t.Fatal(err)
	}
	_, err = sluggable.ResolveRoute(ctx, model.Query[Post](), key, invalid)
	if !errors.Is(err, sluggable.ErrInvalidOptions) {
		t.Fatal(err)
	}
	_, err = sluggable.RouteKey[Post](ctx, nil)
	if !errors.Is(err, sluggable.ErrInvalidOptions) {
		t.Fatal(err)
	}
}

func TestSelfHealingHTTPAndScopedQueries(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	p := Post{Title: "Canonical title", TenantID: 7}
	must(t, model.Create(ctx, &p))
	key := fmt.Sprintf("canonical-title-%d", p.ID)
	c.Get("/posts/" + key).AssertOK().AssertSee("Canonical title")
	c.WithoutRedirects().Get(fmt.Sprintf("/posts/old-title-%d?search=old-title", p.ID)).AssertStatus(308).AssertHeader("Location", "/posts/"+key+"?search=old-title")
	c.Get("/posts/invalid").AssertNotFound()
	c.Get("/posts/missing-9999").AssertNotFound()
	other := Post{Title: "Other tenant", TenantID: 8}
	must(t, model.Create(ctx, &other))
	c.Get(fmt.Sprintf("/posts/other-tenant-%d", other.ID)).AssertNotFound()
	p.DeletedAt = text("deleted")
	must(t, model.Save(ctx, &p))
	c.Get("/posts/" + key).AssertNotFound()
}

func TestCustomActionsAndApplicationIsolation(t *testing.T) {
	pkg := sluggable.New(func(c *sluggable.Config) {
		c.Slugify = func(s, _, _ string) string { return strings.ToUpper(s) }
		c.BuildRouteKey = func(s, id, _ string) string { return id + "--" + s }
		c.ExtractIdentifier = func(s, _ string) (string, bool) { id, _, ok := strings.Cut(s, "--"); return id, ok }
		c.OnStaleURL = func(_ *web.Request, _ *sluggable.StaleURL) *web.Response {
			return web.Text("custom stale response").WithStatus(409)
		}
	})
	c := newApp(t, pkg)
	ctx := c.Context()
	p := Post{Title: "Custom", TenantID: 7}
	must(t, model.Create(ctx, &p))
	slug(t, p, "CUSTOM")
	c.Get(fmt.Sprintf("/posts/%d--old", p.ID)).AssertStatus(409).AssertSee("custom stale response")
	c.Get(fmt.Sprintf("/posts/%d--CUSTOM", p.ID)).AssertOK()
	other := newApp(t, sluggable.New())
	q := Post{Title: "Custom"}
	must(t, model.Create(other.Context(), &q))
	slug(t, q, "custom")
	o := sluggable.DefaultOptions[Post]("title")
	o.Generate = func(_ context.Context, p, _ *Post, _ sluggable.Options[Post]) error {
		p.Slug = text("replacement")
		return nil
	}
	p = Post{Title: "Action", Options: &o}
	must(t, model.Create(ctx, &p))
	slug(t, p, "replacement")
}
