---
title: Translatable slugs
weight: 5
---

Store one slug per locale in a JSON column. The same locale-keyed columns work with `spatie/laravel-translatable-go`, but this package can read and write them directly without a mandatory translation-package dependency.

```go
type Article struct {
    ID    int64                      `json:"id"`
    Title db.JSON[map[string]string] `json:"title"`
    Slug  db.JSON[map[string]string] `json:"slug"`
}

func (*Article) SlugOptions() sluggable.Options[Article] {
    options := sluggable.DefaultOptions[Article]("title")
    options.Translatable = true
    options.Locale = "en"
    options.FallbackLocale = "nl"
    return options
}

func (a *Article) Creating(ctx context.Context) error {
    return sluggable.Creating(ctx, a)
}

func (a *Article) Updating(ctx context.Context, values db.Values) error {
    return sluggable.Updating(ctx, a, values)
}
```

Import `context`, `go.laravel.com/db` and the package. The title and slug columns must hold JSON objects of strings. The package infers locales from translated source columns, combines source values per locale, and checks uniqueness within each locale. Plain string source columns can be combined with translated columns. `FallbackLocale` supplies a missing source translation.

Update the whole JSON column through `model.Update`, or edit the model and use `model.Save`. Existing manually chosen translated slugs are preserved. `PreventOverwrite` keeps filled locales while allowing empty locales to be generated.

## Generating slugs from a callable per locale

When using a callback, provide `Locales`. The callback receives the pending model and the current locale.

```go
options := sluggable.DefaultOptions[Article]("title")
options.Locales = []string{"en", "nl"}
options.Source = func(article *Article, locale string) (string, error) {
    return fmt.Sprintf("%s %d", locale, article.ID), nil
}
```

## Routing

Use `QueryBySlug` or `FindBySlug` in a handler for locale-aware JSON lookup. Go does not override implicit route binding through a PHP trait.

## Finding models by slug

`FindBySlug` searches both the current `Locale` and `FallbackLocale`. Supply a tenant or relationship-constrained builder to retain those filters.

```go
prototype := Article{}
slugs, err := sluggable.For(ctx, &prototype)
if err != nil {
    return err
}
article, err := slugs.FindBySlug(ctx, model.Query[Article](), "my-article")
```

## Self-healing URLs

`SelfHealing` works with translated slugs. The route key uses the configured locale. Stale slugs trigger the same redirect flow described in [Self-healing URLs](basic-usage/self-healing-urls).

## Getting the route key for a specific locale

Use `RouteKey("nl")` to retrieve a locale's key without changing model state:

```go
key, err := slugs.RouteKey("nl")
// "nederlandse-titel-5" when self-healing is enabled
```

The locale is passed to the read operation, not stored temporarily on the model. Nothing needs restoring when the operation returns an error.
