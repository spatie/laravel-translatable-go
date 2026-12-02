package translatable

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/event"
)

// Model exposes raw JSON columns, not localized presentation values.
// Implement it on your own model, using db.JSON[any] or another JSON storage type.
type Model interface {
	TranslatableAttributes() []string
	TranslationAttribute(column string) (any, error)
	SetTranslationAttribute(column string, value any) error
}

// Mutator optionally transforms values before storage and event dispatch.
type Mutator interface {
	MutateTranslation(context.Context, string, string, any) (any, error)
}

// Accessor optionally transforms values for presentation, without changing storage.
type Accessor interface {
	AccessTranslation(string, any) (any, error)
}

// FallbackLocale optionally overrides the configured fallback for a model.
type FallbackLocale interface{ TranslationFallbackLocale() string }

// FallbackPolicy optionally disables fallback for current-locale attribute reads.
type FallbackPolicy interface{ UseTranslationFallback() bool }

var (
	ErrNotTranslatable     = errors.New("attribute is not translatable")
	ErrInvalidTranslations = errors.New("translations must be a JSON object or null")
)

// TranslationHasBeenSetEvent is dispatched after an in-memory translation changes.
// Model is the application-owned model, not a package-owned substitute.
type TranslationHasBeenSetEvent struct {
	Model              Model
	Key, Locale        string
	OldValue, NewValue any
}

// Translations is a locale-specific view over a model. Models and their views are
// mutable and must not be accessed concurrently without application synchronization.
type Translations struct {
	model  Model
	config Config
	locale string
}

// For creates a view. A zero Config has no fallback and uses en for current reads.
func For(model Model, config Config) *Translations {
	return &Translations{model: model, config: config}
}

// UsingLocale changes this view only. Empty selects the configured default.
func (t *Translations) UsingLocale(locale string) *Translations { t.locale = locale; return t }

// Locale returns the view's current locale.
func (t *Translations) Locale() string {
	if t.locale != "" {
		return t.locale
	}
	if t.config.Locale != "" {
		return t.config.Locale
	}
	return "en"
}

// Attributes returns the model's declarations, deduplicated in declaration order.
func (t *Translations) Attributes() []string {
	var result []string
	for _, key := range t.model.TranslatableAttributes() {
		if !slices.Contains(result, key) {
			result = append(result, key)
		}
	}
	return result
}

func (t *Translations) guard(key string) error {
	if !slices.Contains(t.Attributes(), key) {
		return fmt.Errorf("%w: %s", ErrNotTranslatable, key)
	}
	return nil
}

func (t *Translations) raw(key string) (any, error) {
	if err := t.guard(key); err != nil {
		return nil, err
	}
	parts := strings.Split(key, "->")
	value, err := t.model.TranslationAttribute(parts[0])
	if err != nil {
		return nil, err
	}
	for _, part := range parts[1:] {
		if value == nil {
			return nil, nil
		}
		object, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrInvalidTranslations, key)
		}
		value = object[part]
	}
	return value, nil
}

func (t *Translations) allowed(value any) bool {
	if value == nil {
		return t.config.AllowNull
	}
	text, ok := value.(string)
	return !ok || text != "" || t.config.AllowEmptyString
}

// GetTranslations returns raw values, filtered by null/empty settings and locales.
// Pass nil locales for all languages. A non-nil empty slice selects no languages.
func (t *Translations) GetTranslations(key string, locales []string) (map[string]any, error) {
	value, err := t.raw(key)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if value == nil {
		return result, nil
	}
	if list, ok := value.([]any); ok && len(list) == 0 {
		return result, nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrInvalidTranslations, key)
	}
	for locale, value := range object {
		if t.allowed(value) && (locales == nil || slices.Contains(locales, locale)) {
			result[locale] = value
		}
	}
	return result, nil
}

// AllTranslations returns filtered locale maps for every translated attribute.
func (t *Translations) AllTranslations(locales []string) (map[string]any, error) {
	result := map[string]any{}
	for _, key := range t.Attributes() {
		values, err := t.GetTranslations(key, locales)
		if err != nil {
			return nil, err
		}
		result[key] = values
	}
	return result, nil
}

// TranslatedLocales returns sorted locales whose values pass read filtering.
func (t *Translations) TranslatedLocales(key string) ([]string, error) {
	values, err := t.GetTranslations(key, nil)
	if err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(values)), nil
}

// Locales returns the sorted union of translated locales across all attributes.
func (t *Translations) Locales() ([]string, error) {
	all := map[string]bool{}
	for _, key := range t.Attributes() {
		locales, err := t.TranslatedLocales(key)
		if err != nil {
			return nil, err
		}
		for _, locale := range locales {
			all[locale] = true
		}
	}
	return slices.Sorted(maps.Keys(all)), nil
}

// HasTranslation checks the exact locale, never fallback. Null is never present.
func (t *Translations) HasTranslation(key, locale string) (bool, error) {
	if locale == "" {
		locale = t.Locale()
	}
	values, err := t.GetTranslations(key, nil)
	if err != nil {
		return false, err
	}
	return values[locale] != nil, nil
}

// GetTranslation reads an explicit locale and optionally falls back. FallbackAny
// chooses the lexically first allowed locale, because Go maps have no insertion order.
func (t *Translations) GetTranslation(ctx context.Context, key, locale string, fallback bool) (any, error) {
	values, err := t.GetTranslations(key, nil)
	if err != nil {
		return nil, err
	}
	selected := locale
	if _, exists := values[locale]; !exists && fallback {
		fallbackLocale := t.config.FallbackLocale
		if model, ok := t.model.(FallbackLocale); ok {
			fallbackLocale = model.TranslationFallbackLocale()
		}
		if _, exists := values[fallbackLocale]; exists {
			selected = fallbackLocale
		} else if t.config.FallbackAny && len(values) > 0 {
			selected = slices.Sorted(maps.Keys(values))[0]
		}
	}
	value := values[selected]
	base, _, _ := strings.Cut(key, "->")
	raw, err := t.model.TranslationAttribute(base)
	if err != nil {
		return nil, err
	}
	if raw != nil && value == nil && !t.config.AllowNull {
		value = ""
	}
	if selected != locale && t.config.MissingKey != nil {
		replacement, err := t.config.MissingKey(ctx, MissingTranslation{t.model, key, locale, selected, value})
		if err == nil && replacement != nil {
			value = *replacement
		}
	}
	if accessor, ok := t.model.(Accessor); ok {
		return accessor.AccessTranslation(key, value)
	}
	return value, nil
}

// GetAttribute reads the current locale, honoring the model's fallback policy.
func (t *Translations) GetAttribute(ctx context.Context, key string) (any, error) {
	fallback := true
	if model, ok := t.model.(FallbackPolicy); ok {
		fallback = model.UseTranslationFallback()
	}
	return t.GetTranslation(ctx, key, t.Locale(), fallback)
}

// SetAttribute merges a map of locales or sets a scalar/list for the current locale.
func (t *Translations) SetAttribute(ctx context.Context, key string, value any) error {
	if values, ok := value.(map[string]any); ok {
		return t.SetTranslations(ctx, key, values)
	}
	if values, ok := value.([]any); ok && len(values) == 0 {
		return t.SetTranslations(ctx, key, nil)
	}
	return t.SetTranslation(ctx, key, t.Locale(), value)
}

// SetTranslation mutates and writes one locale, then dispatches its Laravel event.
// It does not save the model. A listener error leaves the in-memory change in place.
func (t *Translations) SetTranslation(ctx context.Context, key, locale string, value any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	values, err := t.GetTranslations(key, nil)
	if err != nil {
		return err
	}
	old := values[locale]
	if old == nil {
		old = ""
	}
	if mutator, ok := t.model.(Mutator); ok {
		value, err = mutator.MutateTranslation(ctx, key, locale, value)
		if err != nil {
			return err
		}
	}
	if _, err := json.Marshal(value); err != nil {
		return fmt.Errorf("translation value: %w", err)
	}
	values[locale] = value
	if err := t.write(key, values); err != nil {
		return err
	}
	return event.Dispatch(ctx, TranslationHasBeenSetEvent{t.model, key, locale, old, value})
}

// SetTranslations merges locales. An empty map clears the attribute.
// Bulk writes run in sorted locale order and are not rolled back on later errors.
func (t *Translations) SetTranslations(ctx context.Context, key string, values map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := t.guard(key); err != nil {
		return err
	}
	if len(values) == 0 {
		return t.write(key, map[string]any{})
	}
	for _, locale := range slices.Sorted(maps.Keys(values)) {
		if err := t.SetTranslation(ctx, key, locale, values[locale]); err != nil {
			return err
		}
	}
	return nil
}

// ForgetTranslation removes a locale and replays setters/events for retained locales.
func (t *Translations) ForgetTranslation(ctx context.Context, key, locale string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	values, err := t.GetTranslations(key, nil)
	if err != nil {
		return err
	}
	delete(values, locale)
	if err := t.write(key, map[string]any{}); err != nil {
		return err
	}
	return t.SetTranslations(ctx, key, values)
}

// ForgetTranslations clears the filtered locales, optionally writing JSON null.
func (t *Translations) ForgetTranslations(ctx context.Context, key string, asNull bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	locales, err := t.TranslatedLocales(key)
	if err != nil {
		return err
	}
	for _, locale := range locales {
		if err := t.ForgetTranslation(ctx, key, locale); err != nil {
			return err
		}
	}
	if asNull {
		return t.write(key, nil)
	}
	return nil
}

// ForgetAllTranslations removes one locale from every translatable attribute.
func (t *Translations) ForgetAllTranslations(ctx context.Context, locale string) error {
	for _, key := range t.Attributes() {
		if err := t.ForgetTranslation(ctx, key, locale); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceTranslations removes all old locales, then writes the supplied map.
func (t *Translations) ReplaceTranslations(ctx context.Context, key string, values map[string]any) error {
	if err := t.ForgetTranslations(ctx, key, false); err != nil {
		return err
	}
	return t.SetTranslations(ctx, key, values)
}

func (t *Translations) write(key string, value any) error {
	base, nested, _ := strings.Cut(key, "->")
	if nested == "" {
		return t.model.SetTranslationAttribute(base, value)
	}
	raw, err := t.model.TranslationAttribute(base)
	if err != nil {
		return err
	}
	object, _ := raw.(map[string]any)
	object = maps.Clone(object)
	if object == nil {
		object = map[string]any{}
	}
	writePath(object, nested, value)
	return t.model.SetTranslationAttribute(base, object)
}

func writePath(object map[string]any, key string, value any) {
	part, rest, nested := strings.Cut(key, "->")
	if !nested {
		object[part] = value
		return
	}
	child, _ := object[part].(map[string]any)
	child = maps.Clone(child)
	if child == nil {
		child = map[string]any{}
	}
	object[part] = child
	writePath(child, rest, value)
}

// ToArray serializes the model and applies accessors to every translated locale.
// Passing localized replaces translated maps with current-locale values instead.
// Both return presentation data, never data suitable for persisting translations.
func (t *Translations) ToArray(ctx context.Context, localized bool) (map[string]any, error) {
	data, err := json.Marshal(t.model)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if result == nil {
		return nil, errors.New("model must serialize as an object")
	}
	for _, key := range t.Attributes() {
		base, _, _ := strings.Cut(key, "->")
		if _, selected := result[base]; !selected {
			continue
		}
		var value any
		if localized {
			value, err = t.GetAttribute(ctx, key)
		} else {
			var values map[string]any
			values, err = t.GetTranslations(key, nil)
			if err == nil {
				if accessor, ok := t.model.(Accessor); ok {
					for locale, raw := range values {
						values[locale], err = accessor.AccessTranslation(key, raw)
						if err != nil {
							break
						}
					}
				}
			}
			value = values
		}
		if err != nil {
			return nil, err
		}
		writePath(result, key, value)
	}
	return result, nil
}

// FactoryTranslations repeats value for each locale, or zips []any with locales.
func FactoryTranslations(locales []string, value any) (map[string]any, error) {
	values, list := value.([]any)
	if list && len(values) != len(locales) {
		return nil, errors.New("factory locale and value counts differ")
	}
	result := map[string]any{}
	for i, locale := range locales {
		if list {
			result[locale] = values[i]
		} else {
			result[locale] = value
		}
	}
	return result, nil
}
