---
title: Using the Sluggable attribute
weight: 2
---

This page maps every argument of PHP's `#[Sluggable]` attribute to Go's `Options[T]`. Go has no PHP attributes. Start with `sluggable.DefaultOptions[Post]("title")`, change the options you need, and return them from your model's `SlugOptions` method.

For setup, see [Generating your first slug](getting-started). For callbacks, translatable slugs, finding models, and other customization, see [Using the HasSlug trait](using-the-has-slug-trait).

## `from`

`From` contains the source columns. Defaults to `[]string{"name"}`. Columns are joined using the slug separator before slugification. Pass names to `DefaultOptions[Post]("first_name", "last_name")` or assign `From` directly. `Source` replaces the columns with a callback.

## `to`

`To` is the column the generated slug is written to. Defaults to `"slug"`.

## `separator`

`Separator` is the string used to join words. Defaults to `"-"`.

## `language`

`Language` selects transliteration rules. Defaults to `"en"`. The default action uses Laravel Go's ASCII mappings and handles German umlauts with `"de"`. Laravel Go does not have PHP's full language-dependent transliteration table. Replace `Config.Slugify` when your application needs other rules. An empty language still uses the default ASCII mappings.

## `maxLength`

`MaxLength` truncates the source by Unicode characters before slugification and uniqueness resolution. Defaults to `250`. Transliteration and a uniqueness suffix may push the final value past this limit.

## `unique`

Slugs are unique by default. Set `AllowDuplicates = true` to allow duplicates. On a collision the package appends a numeric suffix. See [Tuning the uniqueness suffix](../advanced-usage/uniqueness).

## `onCreate`

Slugs are generated on create by default. Set `DisableOnCreate = true` to leave the column untouched on create.

## `onUpdate`

Slugs are generated on update by default. Set `DisableOnUpdate = true` for permalinks that should stay fixed after the initial create.

## `preventOverwrite`

Set `PreventOverwrite = true` to skip a destination that is already non-null. A `*string` distinguishes an unset slug from an explicitly empty slug. With a plain `string`, even the empty value is non-null. For translated slugs, filled locales are preserved while empty locales can be generated.

## `selfHealing`

`SelfHealing = true` enables slug-and-primary-key route keys. Use `ResolveRoute` in the handler. Go does not replace Laravel's route binding automatically. See [Self-healing URLs](self-healing-urls).

## `selfHealingSeparator`

`SelfHealingSeparator` is placed between the slug and the identifier. Defaults to `"-"`. Use `"--"` with UUID identifiers so the parser does not split inside the UUID.
