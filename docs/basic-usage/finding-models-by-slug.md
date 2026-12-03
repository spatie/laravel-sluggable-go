---
title: Finding models by slug
weight: 4
---

`FindBySlug` queries the slug column configured through `To`.

```go
post, err := sluggable.FindBySlug[models.Post](ctx, "my-article")
```

For a custom query, bind operations to a model and select columns with the native builder, matching Eloquent's `find()`:

```go
slugs, err := sluggable.For(ctx, &models.Post{})
// Handle err before using slugs.
post, err := slugs.FindBySlug(ctx,
    model.Query[models.Post]().Select("id", "slug", "title"), "my-article")
```

Add extra constraints before the query runs:

```go
post, err := slugs.FindBySlug(ctx,
    model.Query[models.Post]().Where("published", "=", true), "my-article")
```

For translatable slugs, the lookup searches both `Locale` and `FallbackLocale`. These alternatives are grouped so they cannot escape tenant or relationship constraints.

Use `QueryBySlug` when you want to add more query operations yourself. Missing rows return `*db.NotFoundError`, which Laravel maps to HTTP `404`. Database errors propagate normally.
