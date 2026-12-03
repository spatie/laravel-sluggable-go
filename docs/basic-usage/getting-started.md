---
title: Generating your first slug
weight: 1
---

This walkthrough takes a `Post` model from nothing to a working slug in three steps: model hooks, a migration, and a query. An optional fourth step wires the slug into a route with self-healing URLs so renaming a model never breaks an old link.

## 1. Add slug options to the model

Tell the package which column to read from and which to write to. Use your own model type, not a package base model.

```go
package models

import (
    "context"

    "github.com/spatie/laravel-sluggable-go"
    "go.laravel.com/db"
)

type Post struct {
    ID    int64   `json:"id"`
    Title string  `json:"title"`
    Slug  *string `json:"slug"`
}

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

`DefaultOptions` writes to `slug`. Change `To` to use another destination column. Column names follow Laravel Go's native `db` tags and embedded-field mappings.

## 2. Add a slug column to the migration

The package writes the slug into the column you named in the options, so the table needs a matching string column.

```go
func createPosts(ctx context.Context) error {
    return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
        table.ID()
        table.String("title")
        table.String("slug").Nullable().Unique()
    })
}
```

Import `go.laravel.com/schema` and register the migration in `database/migrations/migrations.go`:

```go
var All = []db.Migration{
    {Name: "create_posts_table", Run: createPosts},
}
```

Laravel's application skeleton passes `migrations.All` to `laravel.Options.Migrations` in `bootstrap/app.go`. Add this entry alongside your existing migrations.

The unique constraint is optional. The package appends `-1`, `-2`, etc. on collisions whether or not the database enforces uniqueness, but the constraint is a useful safety net for code paths that bypass model hooks. Concurrent writers can still race, so handle a unique-constraint error and retry the write when needed.

For an existing table, add a nullable column, backfill it through model hooks, and add the unique constraint afterwards. Keep room for a uniqueness suffix beyond `MaxLength`, which limits the source before slugification.

## 3. Use it

Slugs are written when the model is created and regenerated when the model is updated.

```go
post := models.Post{Title: "Hello World"}
err := model.Create(ctx, &post)
// *post.Slug == "hello-world"

err = model.Update(ctx, &post, db.Values{"title": "Hello Universe"})
// *post.Slug == "hello-universe"
```

Import `go.laravel.com/model` and your application's `models` package. The short examples assign errors to `err`. Handle them as usual in your application. `ctx` must carry your Laravel application, such as a request or job context. Bulk query writes do not run model hooks.

## 4. Wire it into a route with self-healing (optional)

Most user-editable content eventually gets renamed, and a renamed slug breaks every existing link unless you opt into self-healing URLs. With self-healing enabled the route key becomes `{slug}-{id}`, the primary key drives the lookup, and a stale slug `308`-redirects to the canonical URL instead of returning a `404`.

Set `options.SelfHealing = true` in `SlugOptions`, then use `ResolveRoute` in your handler. See [Self-healing URLs](self-healing-urls) for a complete handler, including scoped queries and redirects.

## What's next

That is enough for most projects. From here you can:

- Tune the generation rules in [Using the Sluggable attribute](using-the-attribute), which maps PHP attribute arguments to Go options.
- Look slugs up directly with [Finding models by slug](finding-models-by-slug).
- Translate slugs per locale with [Translatable slugs](../translatable-slugs).

## Let the Laravel Boost skill set things up for you

Laravel Boost's Composer discovery does not apply to Go modules. This repository includes Laravel Go's development skills and Spatie's package conventions for coding agents. See [Laravel Boost skill](../laravel-boost-skill).
