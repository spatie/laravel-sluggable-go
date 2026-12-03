---
title: Upgrading
weight: 11
---

## From v0.1.0 to v0.1.1

No breaking changes. You can replace throwaway model bindings with the one-call `FindBySlug`, `ResolveRoute` and `RouteKey` functions. Existing `For` calls continue to work.

When moving from PHP, replace attributes and traits with typed options and model hooks. Register the package explicitly, use native model queries, and wire self-healing handlers explicitly. PHP's Composer discovery, configuration publishing and Boost discovery do not apply.

The initial release is `v0.1.0`. Every later release is the next `v0.1.x` patch, including deliberate breaking changes. Check the [changelog](changelog) before upgrading. The website's `v1` alias is independent of the Go module version.
