# Generate slugs for Laravel Go models

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-sluggable-go?style=flat-square)](https://github.com/spatie/laravel-sluggable-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-sluggable-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-sluggable-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-sluggable-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-sluggable-go)

This package generates a unique slug for any Laravel Go model whenever it is created or updated. Keep your own model types and configure their slug options in Go.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-sluggable-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-sluggable-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-sluggable-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-sluggable-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ sluggable.New() },
    }
}
```

`go get` alone does not activate the package. There are no package-owned tables or migrations.

## Usage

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

Import `context`, `go.laravel.com/db` and `github.com/spatie/laravel-sluggable-go`. Create a `title` and nullable `slug` column in your application's migration. Native `model.Create`, `model.Update` and `model.Save` now run the slug hooks.

For explicit generation without saving, use the one-call shortcut:

```go
err := sluggable.Generate(ctx, &post)
```

Or bind reusable operations with `slugs, err := sluggable.For(ctx, &post)`. Options support multiple source columns, callbacks, custom separators, language rules, length limits, skip conditions, scoped uniqueness and suffix generators. There are also [translated slugs](docs/translatable-slugs.md) and [self-healing URLs](docs/basic-usage/self-healing-urls.md).

Laravel Go uses explicit hooks and route handlers rather than PHP attributes, traits or automatic binding overrides. Bulk SQL writes bypass model hooks. Language-specific ASCII rules beyond the built-in German umlauts require a custom `Config.Slugify` callback.

See the [documentation](https://spatie.be/docs/laravel-sluggable-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-sluggable-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
