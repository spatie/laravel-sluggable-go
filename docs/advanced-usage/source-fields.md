---
title: Combining multiple source columns
weight: 1
---

Pass several column names to `DefaultOptions` and the columns are concatenated using the slug separator before `str.SlugWith` runs.

```go
options := sluggable.DefaultOptions[Author]("first_name", "last_name")
```

Or assign `From` directly:

```go
options.From = []string{"first_name", "last_name"}
```

The result joins the columns with the separator before slugifying.

```go
author := models.Author{FirstName: "John", LastName: "Doe"}
err := model.Create(ctx, &author)
// *author.Slug == "john-doe"
```

For a slug derived from arbitrary logic, such as concatenations, related models or conditional values, use `Source`. See [A closure as the source field](../basic-usage/using-the-has-slug-trait#a-closure-as-the-source-field).
