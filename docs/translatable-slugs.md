---
title: Translatable slugs
weight: 5
---

Use `Translatable` to store one slug per locale. The same locale-keyed columns work with `spatie/laravel-translatable-go`, but this package does not require it.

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

`FindBySlug` searches the current locale and the application fallback locale, configured through `Locale` and `FallbackLocale`. For tenant or relationship constraints, use the bound query form in [Finding models by slug](basic-usage/finding-models-by-slug).

```go
article, err := sluggable.FindBySlug[models.Article](ctx, "my-article")
```

## Self-healing URLs

`SelfHealing` works with translated slugs. The route key uses the configured locale. Stale slugs trigger the same redirect flow described in [Self-healing URLs](basic-usage/self-healing-urls).

## Getting the route key for a specific locale

Use `RouteKey` to retrieve the route key for a given locale without changing model state:

```go
key, err := sluggable.RouteKey(ctx, &article, "nl")
// "nederlandse-titel-5" when self-healing is enabled
```

The locale is passed to the read operation, not stored temporarily on the model. Nothing needs restoring when the operation returns an error.
