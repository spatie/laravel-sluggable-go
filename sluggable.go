// Package sluggable generates unique, optionally translated slugs for Laravel Go models.
package sluggable

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"
)

// ErrInvalidOptions identifies invalid model configuration or unsupported field values.
var ErrInvalidOptions = errors.New("sluggable: invalid options")

// Options configures one application model. Start with DefaultOptions to retain defaults.
// Callbacks receive the pending model, including changes supplied to model.Update.
type Options[T any] struct {
	From                    []string
	To                      string
	Source                  func(*T, string) (string, error)
	Separator               string
	Language                string
	MaxLength               int
	AllowDuplicates         bool
	DisableOnCreate         bool
	DisableOnUpdate         bool
	PreventOverwrite        bool
	SkipWhen                func(*T) bool
	Scope                   func(*model.Builder[T], *T) *model.Builder[T]
	StartSuffixFrom         int
	SuffixOnFirstOccurrence bool
	Suffix                  func(string, int) string
	// Locales enables JSON slugs. With Translatable enabled and no list, source locales are inferred.
	Translatable         bool
	Locales              []string
	Locale               string
	FallbackLocale       string
	SelfHealing          bool
	SelfHealingSeparator string
	// Generate replaces the generation action. It must not persist the model.
	Generate func(context.Context, *T, *T, Options[T]) error
}

// DefaultOptions generates from name into slug unless source columns are provided.
func DefaultOptions[T any](from ...string) Options[T] {
	if len(from) == 0 {
		from = []string{"name"}
	}
	return Options[T]{From: from, To: "slug", Separator: "-", Language: "en", MaxLength: 250,
		StartSuffixFrom: 1, SelfHealingSeparator: "-", Locale: "en"}
}

// Config replaces the low-level slugification and self-healing actions application-wide.
// Model Options can additionally replace the complete generation action.
type Config struct {
	Slugify           func(source, separator, language string) string
	BuildRouteKey     func(slug, identifier, separator string) string
	ExtractIdentifier func(value, separator string) (string, bool)
	OnStaleURL        func(*web.Request, *StaleURL) *web.Response
}

// Package registers immutable application-scoped actions.
type Package struct{ configure []func(*Config) }

// New installs default actions, followed by explicit configuration callbacks.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs fresh action configuration on every application build.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{Slugify: Slugify, BuildRouteKey: BuildRouteKey, ExtractIdentifier: ExtractIdentifier}
	for _, change := range p.configure {
		change(&cfg)
	}
	if cfg.Slugify == nil || cfg.BuildRouteKey == nil || cfg.ExtractIdentifier == nil {
		return fmt.Errorf("%w: actions cannot be nil", ErrInvalidOptions)
	}
	app.Services(&cfg)
	return nil
}

// From returns the actions installed in ctx's application.
func From(ctx context.Context) *Config { return laravel.ServicesOf[*Config](ctx) }

// Slugs binds slug operations to an application's own model and options.
type Slugs[T any] struct {
	value   *T
	options Options[T]
	config  *Config
}

// For uses explicit options, or the model's SlugOptions() Options[T] method.
func For[T any](ctx context.Context, value *T, options ...Options[T]) (*Slugs[T], error) {
	if value == nil {
		return nil, fmt.Errorf("%w: model is nil", ErrInvalidOptions)
	}
	var opts Options[T]
	if len(options) > 1 {
		return nil, fmt.Errorf("%w: supply one options value", ErrInvalidOptions)
	}
	if len(options) == 1 {
		opts = options[0]
	} else if configured, ok := any(value).(interface{ SlugOptions() Options[T] }); ok {
		opts = configured.SlugOptions()
	} else {
		return nil, fmt.Errorf("%w: implement SlugOptions or supply options", ErrInvalidOptions)
	}
	if (len(opts.From) == 0 && opts.Source == nil) || opts.To == "" || opts.MaxLength <= 0 || opts.SelfHealingSeparator == "" {
		return nil, fmt.Errorf("%w: source, destination, positive maximum length and route separator are required", ErrInvalidOptions)
	}
	if opts.StartSuffixFrom < 1 {
		opts.StartSuffixFrom = 1
	}
	return &Slugs[T]{value: value, options: opts, config: From(ctx)}, nil
}

// Generate generates a slug without saving. Lifecycle skip and overwrite flags are ignored.
func Generate[T any](ctx context.Context, value *T, options ...Options[T]) error {
	slugs, err := For(ctx, value, options...)
	if err != nil {
		return err
	}
	return slugs.Generate(ctx)
}

// Creating is called from the model's Creating hook.
func Creating[T any](ctx context.Context, value *T, options ...Options[T]) error {
	s, err := For(ctx, value, options...)
	if err != nil {
		return err
	}
	if s.options.DisableOnCreate || s.options.SkipWhen != nil && s.options.SkipWhen(value) {
		return nil
	}
	return s.generate(ctx, nil, false)
}

// Updating is called from the model's Updating hook. It writes only the pending
// slug column, leaving the receiver unchanged until Laravel commits the update.
// The persisted original is loaded so model.Save and model.Update both preserve manual slugs.
func Updating[T any](ctx context.Context, value *T, values db.Values, options ...Options[T]) error {
	if value == nil {
		return fmt.Errorf("%w: model is nil", ErrInvalidOptions)
	}
	pending := copyModel(*value)
	if err := applyValues(&pending, values); err != nil {
		return err
	}
	s, err := For(ctx, &pending, options...)
	if err != nil {
		return err
	}
	if s.options.DisableOnUpdate {
		return nil
	}
	original, err := model.Find[T](ctx, model.Keys([]T{*value})[0])
	if err != nil {
		return err
	}
	if s.options.SkipWhen != nil && s.options.SkipWhen(&pending) {
		return nil
	}
	if err := s.generate(ctx, &original, false); err != nil {
		return err
	}
	field, err := column(&pending, s.options.To)
	if err != nil {
		return err
	}
	values[s.options.To] = field.Interface()
	return nil
}

// Generate updates the bound model in memory. Save it explicitly afterwards.
func (s *Slugs[T]) Generate(ctx context.Context) error {
	var original *T
	key := model.Keys([]T{*s.value})[0]
	if !reflect.ValueOf(key).IsZero() {
		loaded, err := model.Find[T](ctx, key)
		if err != nil {
			return err
		}
		original = &loaded
	}
	return s.generate(ctx, original, true)
}

func (s *Slugs[T]) generate(ctx context.Context, original *T, force bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o := s.options
	if o.Generate != nil {
		return o.Generate(ctx, s.value, original, o)
	}
	locales, err := s.locales()
	if err != nil {
		return err
	}
	for _, locale := range locales {
		current, present, err := read(s.value, o.To, locale, "")
		if err != nil {
			return err
		}
		if !force && o.PreventOverwrite && present && (locale == "" || current != "") {
			continue
		}
		previous := ""
		if original != nil {
			previous, _, err = read(original, o.To, locale, "")
			if err != nil {
				return err
			}
		}
		base := current
		preserve := current != "" && current != previous
		if locale != "" && current != "" && !preserve && o.Source == nil && original != nil {
			source, err := s.source(original, locale)
			if err != nil {
				return err
			}
			title := s.config.Slugify(source, o.Separator, o.Language)
			tail, numbered := strings.CutPrefix(current, title+o.Separator)
			_, numberErr := strconv.Atoi(tail)
			preserve = current != title && !(title != "" && numbered && numberErr == nil)
		}
		if !preserve {
			source, err := s.source(s.value, locale)
			if err != nil {
				return err
			}
			base = s.config.Slugify(source, o.Separator, o.Language)
		}
		if !o.AllowDuplicates {
			base, err = s.unique(ctx, base, locale)
			if err != nil {
				return err
			}
		}
		if err := write(s.value, o.To, locale, base); err != nil {
			return err
		}
	}
	return nil
}

func (s *Slugs[T]) source(value *T, locale string) (string, error) {
	o := s.options
	var source string
	if o.Source != nil {
		text, err := o.Source(value, locale)
		if err != nil {
			return "", err
		}
		source = text
	} else {
		parts := make([]string, len(o.From))
		for i, field := range o.From {
			text, _, err := read(value, field, locale, o.FallbackLocale)
			if err != nil {
				return "", err
			}
			parts[i] = text
		}
		source = strings.Join(parts, o.Separator)
	}
	runes := []rune(source)
	if len(runes) > o.MaxLength {
		source = string(runes[:o.MaxLength])
	}
	return source, nil
}

func (s *Slugs[T]) unique(ctx context.Context, base, locale string) (string, error) {
	o := s.options
	column := o.To
	if locale != "" {
		column += "->" + locale
	}
	key := model.Keys([]T{*s.value})[0]
	keyField, err := model.KeyField(reflect.TypeFor[T]())
	if err != nil {
		return "", err
	}
	keyColumn := ""
	for _, f := range db.Fields(reflect.TypeFor[T]()) {
		if reflect.DeepEqual(f.Index, keyField.Index) {
			keyColumn = f.Column
			break
		}
	}
	candidate := base
	for iteration := 0; ; iteration++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		query := model.Query[T]().Where(column, "=", candidate)
		if !reflect.ValueOf(key).IsZero() {
			query = query.Where(keyColumn, "!=", key)
		}
		if o.Scope != nil {
			query = query.Scope(func(q *model.Builder[T]) *model.Builder[T] { return o.Scope(q, s.value) })
		}
		exists, err := query.Exists(ctx)
		if err != nil {
			return "", err
		}
		if candidate != "" && !exists && !(o.SuffixOnFirstOccurrence && iteration == 0) {
			return candidate, nil
		}
		suffix := strconv.Itoa(o.StartSuffixFrom + iteration)
		if o.Suffix != nil {
			suffix = o.Suffix(base, iteration)
		}
		candidate = base + o.Separator + suffix
	}
}

// Slugify uses Laravel Go's ASCII transliteration and configurable separators.
// German umlauts use ae, oe and ue. Replace Config.Slugify for other language rules.
func Slugify(source, separator, language string) string {
	if language == "de" {
		source = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "Ä", "Ae", "Ö", "Oe", "Ü", "Ue").Replace(source)
	}
	source = strings.ReplaceAll(source, "€", "EUR")
	source = strings.ReplaceAll(source, "@", separator+"at"+separator)
	return str.SlugWith(str.ASCII(source), separator)
}
