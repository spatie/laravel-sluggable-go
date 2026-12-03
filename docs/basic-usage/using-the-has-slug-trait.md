---
title: Using the HasSlug trait
weight: 3
---

Go models use explicit methods instead of PHP traits. Implement `SlugOptions() sluggable.Options[Post]`, delegate `Creating` and `Updating` to the package, and return the options your model needs. The [getting started](getting-started) page has a complete model.

Keep your own model, table name, key type, validation and additional fields. A `TableName()` method and `db` tags work through the native model API. For UUID or ULID models, use `db:",uuid"` or `db:",ulid"`. See [UUID and ULID models](self-healing-urls#uuid-and-ulid-models).

```go
func (*Post) SlugOptions() sluggable.Options[Post] {
    return sluggable.DefaultOptions[Post]("title")
}
```

Return callbacks from `SlugOptions` when you need any of the following.

## A closure as the source field

Compute the slug from arbitrary model state, including explicitly loaded related models, with `Source`.

```go
options := sluggable.DefaultOptions[Post]("title")
options.Source = func(post *Post, locale string) (string, error) {
    return fmt.Sprintf("%d %s", post.TenantID, post.Title), nil
}
```

Callbacks receive the pending model, including incoming `model.Update` values, and return errors normally. A locale is provided for translated slugs. Relationships are never lazy-loaded. Use a callback for nested source values rather than a dotted PHP attribute path.

## Skip slug generation conditionally

`SkipWhen` runs on every model create or update. Returning `true` leaves the slug column untouched for that write.

```go
options.SkipWhen = func(post *Post) bool {
    return post.Title == "Draft"
}
```

## Scope uniqueness to a subset of rows

`Scope` narrows the uniqueness check, so two records can share a slug as long as they differ on the scope columns.

```go
options.Scope = func(query *model.Builder[Post], post *Post) *model.Builder[Post] {
    return query.Where("tenant_id", "=", post.TenantID)
}
```

Uniqueness queries include all rows by default, including soft-deleted records. Lookup queries retain the constraints you supply. Laravel Go does not install PHP global scopes automatically.

## A custom suffix generator

Replace the default collision suffix with your own. The callback receives the base slug and the zero-based collision iteration.

```go
options.Suffix = func(slug string, iteration int) string {
    return fmt.Sprintf("revision-%d", iteration + 1)
}
```

Choose a generator that can produce free values. Returning the same taken value forever will keep checking until the context is cancelled.

## Find a model by its slug

The package provides a `FindBySlug` helper so you don't have to hand-write the `Where`.

```go
post, err := sluggable.FindBySlug[models.Post](ctx, "hello-world")
```

See [Finding models by slug](finding-models-by-slug) for custom queries.

## Regenerate a slug on demand

The one-call shortcut generates outside the normal save lifecycle. Call `model.Save` afterwards to persist the new value.

```go
err := sluggable.Generate(ctx, &post)
// Handle err before saving.
err = model.Save(ctx, &post)
```

This bypasses lifecycle skip and overwrite controls. Explicitly changed manual slugs remain authoritative and still pass through uniqueness checks. Existing translated custom slugs are preserved, matching PHP's locale-aware behavior.

For several operations, use `slugs, err := sluggable.For(ctx, &post)` and check the error once. You may also pass an explicit `Options[Post]` to `For`, `Generate`, `Creating` or `Updating` instead of implementing `SlugOptions`.

## Translatable slugs

Generate one slug per locale with JSON columns. See [Translatable slugs](../translatable-slugs).

## Self-healing URLs

Enable `SelfHealing` in the options and resolve keys explicitly in your route handler. See [Self-healing URLs](self-healing-urls).

## Pending updates

Use typed values in `db.Values`, matching the model fields, including `db.JSON` fields. Nullable pointer fields also accept their underlying value, so a `*string` slug accepts either a string or a pointer. The hook loads the persisted original to distinguish a manual slug from a generated one, then generates against a detached pending model. The slug joins the same transaction as the model write.

Update whole JSON columns rather than `column->locale` paths. SQL expressions cannot be evaluated in memory by slug callbacks. For SQL-expression updates, use a native bulk query that bypasses hooks and regenerate affected models explicitly afterwards.
