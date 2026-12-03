# Generate slugs when saving Laravel Go models

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-sluggable-go?style=flat-square)](https://github.com/spatie/laravel-sluggable-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-sluggable-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-sluggable-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-sluggable-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-sluggable-go)

This package generates a unique slug for any Laravel Go model whenever it is created or updated. Add slug options and model hooks and the package handles the rest.

```go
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

```go
post := models.Post{Title: "activerecord is awesome"}
err := model.Create(ctx, &post)
// *post.Slug == "activerecord-is-awesome"
```

For features that need closures (custom source callables, scoped uniqueness, conditional skip, custom suffix generators), return callbacks from `SlugOptions`.

## Highlights

- **Unique slugs out of the box**, with a configurable `-1`, `-2`, ... suffix on collisions.
- **Self-healing URLs**: route keys that combine the slug with the primary key (`hello-world-5`) so renaming a model never breaks an existing link. Stale slugs return a `308` redirect to the canonical URL.
- **Translatable slugs** through locale-keyed JSON columns, compatible with `spatie/laravel-translatable-go`.
- **Overridable actions**: swap the slug generator or the self-healing URL logic for your own callbacks.

Self-healing URLs combine the slug with the primary key. Enable `SelfHealing` in the model's options and use `sluggable.ResolveRoute` in the handler.

```go
func (*Post) SlugOptions() sluggable.Options[Post] {
    options := sluggable.DefaultOptions[Post]("title")
    options.SelfHealing = true
    return options
}

// /posts/hello-world-5   → 200
// /posts/old-title-5     → 308 to /posts/hello-world-5
```

Spatie is a web design agency based in Antwerp, Belgium. You'll find an overview of all our open source projects [on our website](https://spatie.be/opensource).

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-sluggable-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-sluggable-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Documentation

All documentation is available [on our documentation site](https://spatie.be/docs/laravel-sluggable-go/v1/introduction).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-sluggable-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-sluggable-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{sluggable.New()},
    }
}
```

`go get` alone does not activate the package. There are no package-owned tables or migrations. See [Generating your first slug](https://spatie.be/docs/laravel-sluggable-go/v1/basic-usage/getting-started) for the complete model, imports and migration.

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details.

## Security

If you've found a bug regarding security please mail [security@spatie.be](mailto:security@spatie.be) instead of using the issue tracker.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-sluggable-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
