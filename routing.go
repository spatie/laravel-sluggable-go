package sluggable

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// StaleURL carries the resolved model and its canonical key without writing to the database.
type StaleURL struct {
	Model     any
	Incoming  string
	Canonical string
}

func (e *StaleURL) Error() string {
	return fmt.Sprintf("sluggable: stale route key %q, canonical key is %q", e.Incoming, e.Canonical)
}

// BuildRouteKey combines a slug with its persistence identifier.
func BuildRouteKey(slug, identifier, separator string) string {
	if slug == "" {
		return identifier
	}
	return slug + separator + identifier
}

// ExtractIdentifier splits at the last separator. Use -- for UUID identifiers.
func ExtractIdentifier(value, separator string) (string, bool) {
	if separator == "" {
		return "", false
	}
	i := strings.LastIndex(value, separator)
	if i < 0 || i+len(separator) == len(value) {
		return "", false
	}
	return value[i+len(separator):], true
}

// RouteKey returns the model's slug or self-healing key, optionally for a locale.
func RouteKey[T any](ctx context.Context, value *T, locale ...string) (string, error) {
	slugs, err := For(ctx, value)
	if err != nil {
		return "", err
	}
	return slugs.RouteKey(locale...)
}

// FindBySlug finds a model using its SlugOptions or explicit options.
// Use For and a scoped query when the lookup needs additional constraints.
func FindBySlug[T any](ctx context.Context, slug string, options ...Options[T]) (T, error) {
	var value T
	slugs, err := For(ctx, &value, options...)
	if err != nil {
		return value, err
	}
	return slugs.FindBySlug(ctx, model.Query[T](), slug)
}

// ResolveRoute resolves a route key while retaining the supplied query constraints.
func ResolveRoute[T any](ctx context.Context, query *model.Builder[T], key string, options ...Options[T]) (T, error) {
	var value T
	slugs, err := For(ctx, &value, options...)
	if err != nil {
		return value, err
	}
	return slugs.ResolveRoute(ctx, query, key)
}

// RouteKey returns a slug, or a self-healing slug-and-primary-key value.
// Pass a locale to read translated slugs without changing model state.
func (s *Slugs[T]) RouteKey(locale ...string) (string, error) {
	lang := ""
	if s.options.Translatable || len(s.options.Locales) > 0 {
		lang = s.options.Locale
	}
	if len(locale) > 0 {
		lang = locale[0]
	}
	slug, _, err := read(s.value, s.options.To, lang, "")
	if err != nil {
		return "", err
	}
	if !s.options.SelfHealing {
		return slug, nil
	}
	return s.config.BuildRouteKey(slug, fmt.Sprint(model.Keys([]T{*s.value})[0]), s.options.SelfHealingSeparator), nil
}

// QueryBySlug preserves the caller's query constraints, including tenant and deletion filters.
// Locale lookup includes FallbackLocale, matching PHP's findBySlug behavior.
func (s *Slugs[T]) QueryBySlug(query *model.Builder[T], slug string) *model.Builder[T] {
	o := s.options
	if !o.Translatable && len(o.Locales) == 0 {
		return query.Where(o.To, "=", slug)
	}
	return query.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
		q = q.Where(o.To+"->"+o.Locale, "=", slug)
		if o.FallbackLocale != "" {
			q = q.OrWhere(o.To+"->"+o.FallbackLocale, "=", slug)
		}
		return q
	})
}

// FindBySlug finds the configured application model through the supplied scoped query.
func (s *Slugs[T]) FindBySlug(ctx context.Context, query *model.Builder[T], slug string) (T, error) {
	return s.QueryBySlug(query, slug).First(ctx)
}

// ResolveRoute resolves a canonical key or returns StaleURL with the resolved model.
// Named-column lookups should use the native query builder instead of this method.
func (s *Slugs[T]) ResolveRoute(ctx context.Context, query *model.Builder[T], key string) (T, error) {
	var zero T
	if !s.options.SelfHealing {
		return s.FindBySlug(ctx, query, key)
	}
	id, ok := s.config.ExtractIdentifier(key, s.options.SelfHealingSeparator)
	if !ok {
		return zero, &db.NotFoundError{}
	}
	value, err := query.Find(ctx, id)
	if err != nil {
		return zero, err
	}
	bound := *s
	bound.value = &value
	canonical, err := bound.RouteKey()
	if err != nil {
		return zero, err
	}
	if canonical != key {
		return value, &StaleURL{Model: &value, Incoming: key, Canonical: canonical}
	}
	return value, nil
}

// Redirect returns the configured stale-URL response or a 308 redirect. Only the
// matching path segment changes. Query strings and neighboring parameters remain intact.
func (c *Config) Redirect(r *web.Request, stale *StaleURL) *web.Response {
	if c.OnStaleURL != nil {
		return c.OnStaleURL(r, stale)
	}
	segments := strings.Split(r.URL.EscapedPath(), "/")
	for i, segment := range segments {
		decoded, err := url.PathUnescape(segment)
		if err == nil && decoded == stale.Incoming {
			segments[i] = url.PathEscape(stale.Canonical)
			break
		}
	}
	path := strings.Join(segments, "/")
	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	return web.Redirect(path).WithStatus(http.StatusPermanentRedirect)
}
