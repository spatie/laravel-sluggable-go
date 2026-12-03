---
title: Installation & setup
weight: 3
---

Install the package with Go:

```sh
go get github.com/spatie/laravel-sluggable-go@v0.1.0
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

Go applications do not publish a PHP configuration file. Pass callbacks to `sluggable.New` to replace application-wide actions. Each model returns its own typed `Options` for generation rules.

See [Overriding actions](advanced-usage/overriding-actions) for details.
