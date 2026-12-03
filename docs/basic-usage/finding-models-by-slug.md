---
title: Finding models by slug
weight: 4
---

`FindBySlug` queries the slug column configured through `To`. The result is your model type.

```go
prototype := Post{}
slugs, err := sluggable.For(ctx, &prototype)
if err != nil {
    return err
}
post, err := slugs.FindBySlug(ctx, model.Query[Post](), "my-article")
```

Select columns with the native builder, matching PHP's `columns` argument:

```go
post, err := slugs.FindBySlug(ctx,
    model.Query[Post]().Select("id", "slug", "title"), "my-article")
```

Add extra constraints before the query runs:

```go
post, err := slugs.FindBySlug(ctx,
    model.Query[Post]().Where("tenant_id", "=", tenantID), "my-article")
```

For translatable slugs, the lookup searches both `Locale` and `FallbackLocale`. These alternatives are grouped so they cannot escape tenant or relationship constraints.

Use `QueryBySlug` when you want to add more query operations yourself. Missing rows return `*db.NotFoundError`, which Laravel maps to HTTP `404`. Database errors propagate normally.
