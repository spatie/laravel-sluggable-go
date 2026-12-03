---
title: Overriding the underlying actions
weight: 3
---

The package delegates low-level work to actions that can each be swapped for your own.

- `Options[T].Generate` replaces the complete generation action for a model.
- `Config.Slugify` replaces source-to-slug conversion.
- `Config.BuildRouteKey` composes the self-healing route key.
- `Config.ExtractIdentifier` reads the identifier from an incoming route key.

## Publishing the config

Go has no published PHP config file or subclass names. Configure callbacks when registering `sluggable.New`. Each application receives fresh actions on registration. Do not register a second service of the same type to override these actions.

```go
sluggable.New(func(config *sluggable.Config) {
    config.Slugify = func(source, separator, language string) string {
        return strings.ToUpper(sluggable.Slugify(source, separator, language))
    }
})
```

`Options.Generate` receives the context, pending model, persisted original or nil on create, and options. It must update the pending model without saving it. Return an error to abort the surrounding write. Use `Source`, `SkipWhen`, `Scope` or `Suffix` when only that part needs to change.

## Example: uppercase slugs in the route key

Wrap the default build action:

```go
sluggable.New(func(config *sluggable.Config) {
    config.BuildRouteKey = func(slug, identifier, separator string) string {
        return sluggable.BuildRouteKey(strings.ToUpper(slug), identifier, separator)
    }
})
```

## Example: putting the identifier first

The default route key looks like `hello-world-5`. To flip it to `5--hello-world`, override both self-healing actions: one to build the new format, one to parse it back into an identifier.

```go
sluggable.New(func(config *sluggable.Config) {
    config.BuildRouteKey = func(slug, identifier, separator string) string {
        return identifier + separator + slug
    }
    config.ExtractIdentifier = func(value, separator string) (string, bool) {
        identifier, _, found := strings.Cut(value, separator)
        return identifier, found && identifier != ""
    }
})
```

Set the model's `SelfHealingSeparator` to `"--"`. Pick a separator that does not occur inside the primary key. Numeric IDs and ULIDs do not contain hyphens. UUIDs contain single hyphens.

A post with id `5` and slug `hello-world` now exposes `5--hello-world` as its route key. A stale key like `5--old-title` still resolves the post and redirects to the canonical URL.
