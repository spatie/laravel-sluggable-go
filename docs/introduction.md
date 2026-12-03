---
title: Introduction
weight: 1
---

This package generates a unique slug for any Laravel Go model whenever it is created or updated. Add slug options and model hooks and the package takes care of the rest.

```go
func (*Post) SlugOptions() sluggable.Options[Post] {
    return sluggable.DefaultOptions[Post]("title")
}

func (p *Post) Creating(ctx context.Context) error {
    return sluggable.Creating(ctx, p)
}

func (p *Post) Updating(ctx context.Context, values db.Values) error {
    return sluggable.Updating(ctx, p, values)
}
```

`Post` is your application's model. Slugs are produced by Laravel Go's `str.ASCII` and `str.SlugWith` helpers, which transliterate, lowercase and replace spaces with a configurable separator. German umlauts have language-specific handling. You can replace slugification for other language rules.

Head to [Generating your first slug](basic-usage/getting-started) for the migration, the model, and the route lookup in one walkthrough.

On top of generation, this package also ships:

- **Self-healing URLs**: route keys that combine the slug with the primary key so changing a slug never breaks existing links.
- **Translatable slugs**: locale-keyed JSON columns compatible with `spatie/laravel-translatable-go`.
- **Overridable actions**: swap the slug generator or the self-healing URL logic for your own callbacks.

Laravel Go uses explicit model hooks instead of PHP attributes or traits. See [Using the Sluggable attribute](basic-usage/using-the-attribute) for the options mapping and [Using the HasSlug trait](basic-usage/using-the-has-slug-trait) for model customization.

## Self-healing URLs at a glance

Rename a post and its URL changes with it. Every bookmark, search result, and shared link pointing at the old URL now returns a `404`.

Enable `SelfHealing` and the route key becomes `{slug}-{id}`. The primary key resolves the model, so the slug can change without breaking lookups. Old URLs return a `308` redirect to the current one.

Read the full story in [Self-healing URLs](basic-usage/self-healing-urls).
