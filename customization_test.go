package sluggable_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/spatie/laravel-sluggable-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

type ProductFields struct {
	ID   string  `json:"id" db:"product_id,uuid"`
	Name string  `json:"name" db:"product_name"`
	URL  *string `json:"url" db:"url_key"`
}

type Product struct {
	*ProductFields
	Catalog string `json:"catalog"`
}

func (Product) TableName() string { return "catalog_products" }
func (p *Product) SlugOptions() sluggable.Options[Product] {
	o := sluggable.DefaultOptions[Product]("product_name")
	o.To = "url_key"
	o.SelfHealing = true
	o.SelfHealingSeparator = "--"
	o.Scope = func(q *model.Builder[Product], p *Product) *model.Builder[Product] {
		return q.Where("catalog", "=", p.Catalog)
	}
	o.DisableOnUpdate = p.Catalog == "locked"
	return o
}
func (p *Product) Creating(ctx context.Context) error { return sluggable.Creating(ctx, p) }
func (p *Product) Updating(ctx context.Context, values db.Values) error {
	return sluggable.Updating(ctx, p, values)
}

func TestCustomModelColumnsEmbeddedFieldsAndUUIDs(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	must(t, schema.Create(ctx, "catalog_products", func(b *schema.Blueprint) {
		b.String("product_id").Primary()
		b.String("product_name")
		b.String("url_key").Nullable()
		b.String("catalog")
	}))
	p := Product{ProductFields: &ProductFields{Name: "Custom product"}, Catalog: "shop"}
	must(t, model.Create(ctx, &p))
	if len(p.ID) != 36 || *p.URL != "custom-product" {
		t.Fatalf("%+v", p)
	}
	q := Product{ProductFields: &ProductFields{Name: "Custom product"}, Catalog: "shop"}
	must(t, model.Create(ctx, &q))
	if *q.URL != "custom-product-1" {
		t.Fatal(*q.URL)
	}
	must(t, model.Update(ctx, &p, db.Values{"product_name": "Renamed"}))
	if *p.URL != "renamed" {
		t.Fatal(*p.URL)
	}
	s, err := sluggable.For(ctx, &p)
	must(t, err)
	key, err := s.RouteKey()
	must(t, err)
	if key != "renamed--"+p.ID {
		t.Fatal(key)
	}
	found, err := s.ResolveRoute(ctx, model.Query[Product]().Where("catalog", "=", "shop"), key)
	must(t, err)
	if found.ID != p.ID || found.Catalog != "shop" {
		t.Fatalf("%+v", found)
	}
	must(t, model.Update(ctx, &p, db.Values{"product_name": "Do not regenerate", "catalog": "locked"}))
	if *p.URL != "renamed" {
		t.Fatal("options were not evaluated on pending model")
	}
}

func TestPendingCallbacksAndFailedWritesLeaveModelStateIntact(t *testing.T) {
	c := newApp(t, sluggable.New())
	ctx := c.Context()
	o := sluggable.DefaultOptions[Post]("title")
	o.Source = func(p *Post, _ string) (string, error) {
		return p.Title + " " + strings.Repeat("x", int(p.TenantID)), nil
	}
	o.Scope = func(q *model.Builder[Post], p *Post) *model.Builder[Post] {
		return q.Where("tenant_id", "=", p.TenantID)
	}
	p := Post{Title: "Pending", TenantID: 1, Options: &o}
	must(t, model.Create(ctx, &p))
	must(t, model.Update(ctx, &p, db.Values{"title": "Incoming", "tenant_id": int64(3)}))
	slug(t, p, "incoming-xxx")
	want := errors.New("generation failed")
	o.Generate = func(_ context.Context, p, _ *Post, _ sluggable.Options[Post]) error {
		p.Slug = text("mutated")
		return want
	}
	err := model.Update(ctx, &p, db.Values{"title": "Must roll back"})
	if !errors.Is(err, want) {
		t.Fatal(err)
	}
	if p.Title != "Incoming" {
		t.Fatal(p.Title)
	}
	slug(t, p, "incoming-xxx")
	c.AssertDatabaseHas("posts", db.Values{"id": p.ID, "title": "Incoming", "slug": "incoming-xxx"})
	o.Generate = nil
	must(t, model.Update(ctx, &p, db.Values{"slug": "chosen-manually"}))
	slug(t, p, "chosen-manually")
}

func ExampleSlugify() {
	fmt.Println(sluggable.Slugify("Hello World", "-", "en"))
	// Output: hello-world
}
