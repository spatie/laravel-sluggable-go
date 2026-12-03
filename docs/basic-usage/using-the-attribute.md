---
title: Using the Sluggable attribute
weight: 2
---

This page documents every argument of PHP's `#[Sluggable]` attribute and its equivalent in Go's `Options[T]`. Go has no PHP attributes. Start with `sluggable.DefaultOptions[Post]("title")`, change the options you need, and return them from your model's `SlugOptions` method.

For setup, see [Generating your first slug](getting-started). For callbacks, translatable slugs, finding models, and other customization, see [Using the HasSlug trait](using-the-has-slug-trait).

## `from`

The source columns. Pass a single column name to `DefaultOptions` to slugify its value, or several column names to join them with the slug separator before slugification. `From` defaults to `[]string{"name"}`. See [Combining multiple source columns](../advanced-usage/source-fields).

## `to`

The column the generated slug is written to. `To` defaults to `"slug"`.

## `separator`

The string `str.SlugWith` uses to join words. `Separator` defaults to `"-"`.

## `language`

`Language` selects transliteration rules. Defaults to `"en"`. The default action uses Laravel Go's ASCII mappings and handles German umlauts with `"de"`. Laravel Go does not have PHP's full language-dependent transliteration table. Replace `Config.Slugify` when your application needs other rules. An empty language still uses the default ASCII mappings.

## `maxLength`

`MaxLength` truncates the source by Unicode characters before slugification and uniqueness resolution. Defaults to `250`. Transliteration and a uniqueness suffix may push the final value past this limit.

## `unique`

By default, the package appends a numeric suffix (`-1`, `-2`, etc.) on collisions so the slug column stays unique. Set `AllowDuplicates = true` to allow duplicates. To start the suffix from a different number or always force a suffix, see [Tuning the uniqueness suffix](../advanced-usage/uniqueness).

## `onCreate`

By default, a slug is generated as the model is first persisted. Set `DisableOnCreate = true` to leave the column untouched on create.

## `onUpdate`

Slugs are generated on update by default. Set `DisableOnUpdate = true` for permalinks that should stay fixed after the initial create.

## `preventOverwrite`

When `PreventOverwrite` is `true`, the package skips slug generation if the destination column already holds a non-null value. Defaults to `false`. Useful when users provide their own slugs and the package should not stomp on them.

A `*string` distinguishes an unset slug from an explicitly empty slug. With a plain `string`, even the empty value is non-null. For translated slugs, filled locales are preserved while empty locales can be generated.

## `selfHealing`

Enables self-healing route keys. `SelfHealing` defaults to `false`. Use `ResolveRoute` in the handler. Go does not replace Laravel's route binding automatically. See [Self-healing URLs](self-healing-urls).

## `selfHealingSeparator`

The string placed between the slug and the identifier in the self-healing route key. `SelfHealingSeparator` defaults to `"-"`. Use `"--"` with UUID identifiers so the parser does not split inside the UUID. See [Self-healing URLs](self-healing-urls).
