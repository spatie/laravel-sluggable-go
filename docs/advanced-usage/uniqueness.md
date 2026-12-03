---
title: Tuning the uniqueness suffix
weight: 2
---

Slugs are unique by default. On a collision, the package appends a counter starting at `1` (for example `this-is-an-example`, `this-is-an-example-1`, `this-is-an-example-2`). Two options change how that suffix is generated.

## Starting the counter at a different number

`StartSuffixFrom` sets the first numeric suffix used on a collision. Values below `1` become `1`.

```go
options := sluggable.DefaultOptions[Post]("title")
options.StartSuffixFrom = 2
```

## Always append a suffix, even on the first record

`SuffixOnFirstOccurrence` adds a suffix even when the slug would otherwise be unique. Instead of `this-is-an-example`, `this-is-an-example-1`, you get `this-is-an-example-1`, `this-is-an-example-2`.

```go
options.SuffixOnFirstOccurrence = true
```

The lowest free suffix is reused. A manually stored `example-01` does not reserve `example-1`. Separators containing SQL LIKE wildcards work because uniqueness uses bound equality queries.

For a non-numeric or otherwise custom suffix, use `Suffix`. See [A custom suffix generator](../basic-usage/using-the-has-slug-trait#a-custom-suffix-generator).
