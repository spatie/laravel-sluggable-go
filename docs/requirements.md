---
title: Requirements
weight: 2
---

This package requires **Go 1.27+** and **Laravel Go `go.laravel.com v0.1.0`**.

The package's test suite uses Laravel Go's isolated test applications and SQLite. Applications do not need to use SQLite.

For translatable slugs, use locale-keyed `db.JSON` columns. These work with `spatie/laravel-translatable-go` without requiring that package for plain slug generation.
