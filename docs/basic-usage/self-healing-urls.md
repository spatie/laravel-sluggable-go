---
title: Self-healing URLs
weight: 5
---

Say you publish a blog post titled "Hello World". Its URL is `/posts/hello-world`. A few days later you realise the title should have been "Hello Universe", so you update it. The slug regenerates to `hello-universe` and the URL becomes `/posts/hello-universe`. Every search engine result, every shared link, every bookmark pointing at `/posts/hello-world` now returns `404`.

Self-healing URLs fix this. The route key becomes `{slug}-{id}`. The slug part can change without breaking lookups, because the primary key still resolves the model. Stale slugs trigger a `308` redirect to the canonical URL.

## Enabling

Set `SelfHealing` in the model's options. Keep the create and update hooks from [Generating your first slug](getting-started).

```go
func (*Post) SlugOptions() sluggable.Options[Post] {
    options := sluggable.DefaultOptions[Post]("title")
    options.SelfHealing = true
    return options
}
```

With default options, a post with id `5` and title "Hello World" exposes `hello-world-5`:

```go
key, err := sluggable.RouteKey(ctx, &post)
```

## Request behavior

Go routes use an explicit handler rather than PHP's automatic trait-based binding. Resolve the incoming key, handle a stale URL, and let Laravel handle other errors:

```go
func Show(r *web.Request) *web.Response {
    post, err := sluggable.ResolveRoute(r, model.Query[models.Post](), r.PathValue("post"))
    var stale *sluggable.StaleURL
    if errors.As(err, &stale) {
        return sluggable.From(r).Redirect(r, stale)
    }
    if err != nil {
        return web.Fail(err)
    }
    return web.JSON(post)
}
```

Put `Show` in `handlers/posts/posts.go`. Import `errors`, `go.laravel.com/model`, `go.laravel.com/web`, your application's `models` package and the sluggable package. Register the handler in `routes/web.go` with `route.Get("/posts/{post}", posts.Show)`.

| Incoming path | Result |
| --- | --- |
| `/posts/hello-world-5` | `200 OK` with the resolved model. |
| `/posts/outdated-slug-5` | `308 Permanent Redirect` to `/posts/hello-world-5`. |
| `/posts/hello-world-99` | `404 Not Found` when id `99` does not exist. |
| `/posts/hello-world` | `404 Not Found` when the extracted identifier does not resolve. |

Use native query lookups for explicitly named columns rather than passing them through `ResolveRoute`.

The redirect uses `308` rather than the more familiar `301` because `308` preserves the request method when followed. A stale `PUT`, `PATCH`, or `DELETE` to a self-healing URL still arrives at the canonical route as the same verb. With `301`, clients are allowed to rewrite the method to `GET`, which would turn the request into a `405 Method Not Allowed` on resource routes. Search engines treat both statuses the same for ranking, so SEO is unaffected. To return something else, see [Customizing the redirect](#customizing-the-redirect) below.

## Scoped bindings and query-based lookups

Pass a constrained native query to `ResolveRoute`. It adds the extracted primary key to the query you supplied. A post belonging to another author still returns `404`.

```go
query := model.Query[models.Post]().Where("tenant_id", "=", tenantID).WhereNull("deleted_at")
post, err := sluggable.ResolveRoute(ctx, query, incomingKey)
```

Relationship queries can be passed in the same way. Existing query constraints remain in place. Add your application's soft-delete filter explicitly. The package does not install PHP's global scopes or intercept scoped route binding.

For a query that should accept stale keys without redirecting, inspect `*sluggable.StaleURL` and use the model returned alongside it. Other errors must still propagate.

## UUID and ULID models

Use Laravel Go's native primary key generation on your own model:

```go
type Product struct {
    ID    string  `json:"id" db:",uuid"`
    Title string  `json:"title"`
    Slug  *string `json:"slug"`
}
```

Use `db:",ulid"` for ULIDs. There are no conflicting PHP traits to combine. Generation, persistence and self-healing lookups retain the native identifier type.

For UUID primary keys, use a separator that does not occur inside the UUID, such as `"--"`. The default parser splits at the last separator, so `"-"` would split inside a UUID. Keep the same separator when upgrading so existing URLs remain valid.

## Translatable slugs

Self-healing also works with translated slugs. The route key uses `Options.Locale`. `RouteKey("nl")` reads another locale without changing the model or options.

Named slug lookups use `QueryBySlug` or `FindBySlug` with the configured locale. See [Translatable slugs](../translatable-slugs).

## Choosing a separator

The default separator is `"-"`. Choose a separator that does not occur in identifiers.

```go
options.SelfHealingSeparator = "--"
// route key: "hello-world--5"
```

An empty slug builds an identifier-only route key, matching PHP's build action. The default extractor requires a separator and therefore does not resolve identifier-only values. Replace both actions if empty slugs need to be routable.

## Customizing the redirect

When an incoming key is stale, `ResolveRoute` returns `*sluggable.StaleURL`. Its `Model`, `Incoming` and `Canonical` fields describe the resolved model and both keys. The default response is a `308` redirect that replaces the matching path segment and preserves the query string.

```go
sluggable.New(func(config *sluggable.Config) {
    config.OnStaleURL = func(r *web.Request, stale *sluggable.StaleURL) *web.Response {
        return web.Redirect("/posts/" + url.PathEscape(stale.Canonical)).WithStatus(307)
    }
})
```

Import `net/url` for `url.PathEscape`. You can log stale access, render an old-link notification, or refuse a redirect based on request state.

## Changing the URL format

To use a different layout, for example `{id}--{slug}`, swap the actions that build and parse the route key. See [Putting the identifier first](../advanced-usage/overriding-actions#example-putting-the-identifier-first).

## Under the hood

### A fresh request

When someone visits `/posts/hello-world-5`, the package splits the URL at the last separator. The right side is the primary key, so it goes looking for the post with id `5`. It finds the post, confirms that its current slug is still `hello-world`, and hands the model to your handler. Nothing special happens. The request is served normally.

### A stale link

Now imagine you rename the post to "Hello Universe". The slug in the database becomes `hello-universe`, but the old link `/posts/hello-world-5` is still floating around on Twitter, in Google's index, and in somebody's bookmarks.

When that old link hits your app, the package again pulls `5` off the end and loads the post. This time the slug in the URL does not match the post's current slug, so the package returns `StaleURL`. Your handler sends back a `308` redirect to `/posts/hello-universe-5`. The visitor (or the search engine crawler) follows the redirect and lands on the canonical URL.

### No database writes

The package only reads during route resolution. Your slug column is updated the usual way, through model hooks, when you save the model. Visiting a stale URL doesn't regenerate a slug, doesn't store the old one anywhere, and doesn't leave any trace.

Because the lookup is always by primary key, the slug column doesn't need to be unique, and changing a title never orphans an existing link.

## When you don't need self-healing

If your slug truly never changes after creation, a native slug-column query is enough. Use `FindBySlug` or `QueryBySlug`. Be aware that any future change to the slug column breaks every existing link, which is exactly the situation self-healing exists to prevent.
