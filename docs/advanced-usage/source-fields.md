---
title: Combining multiple source columns
weight: 1
---

Pass several column names to `DefaultOptions` and the columns are concatenated using the slug separator before slugification runs.

```go
options := sluggable.DefaultOptions[Author]("first_name", "last_name")
```

Or assign `From` directly:

```go
options.From = []string{"first_name", "last_name"}
```

An author with first name `John` and last name `Doe` gets `john-doe`.

For a slug derived from arbitrary logic, such as concatenations, related models or conditional values, use `Source`. See [A closure as the source field](../basic-usage/using-the-has-slug-trait#a-closure-as-the-source-field).
