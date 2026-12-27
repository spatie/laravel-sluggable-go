---
title: Installation & setup
weight: 3
---

## Upgrading to v0.1.4

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Install the package with Go:

```sh
go get github.com/spatie/laravel-sluggable-go@v0.1.4
```

Register the package explicitly in `bootstrap/app.go`:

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

The package has no tables of its own. Add a slug column to each application model's migration. See [Generating your first slug](basic-usage/getting-started).

## Publishing the config file (optional)

The package ships with configurable actions. Configuration is only required if you want to swap one of the default actions for your own callback. Go applications do not publish a PHP configuration file. Configure the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{
    sluggable.New(func(config *sluggable.Config) {
        config.Slugify = customSlugify
    }),
},
```

`customSlugify` has the signature `func(source, separator, language string) string`. Each model returns its own typed `Options` for generation rules.

See [Overriding actions](advanced-usage/overriding-actions) for details.
