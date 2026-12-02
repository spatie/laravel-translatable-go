---
title: Handling missing translations
weight: 7
---

Sometimes your model doesn't have a requested translation. Using fallback functionality, you can decide what should happen. Configure it through the package's `New` callback or a view-specific `Config`.

### Falling back to a specific locale

```go
translatable.New(func(cfg *translatable.Config) {
    cfg.FallbackLocale = "fr"
})
```

Registration uses `TRANSLATABLE_FALLBACK_LOCALE`, then `APP_FALLBACK_LOCALE`, then `en` by default. An explicitly configured empty fallback disables the configured locale. `GetTranslation(ctx, key, locale, false)` never falls back.

### Fallback locale per model

Define `TranslationFallbackLocale() string` on your model to override the package fallback. Only that selected fallback is tried. If it has no value, the package fallback is not tried afterward.

### Falling back to any locale

Set `cfg.FallbackAny = true` to return another translation when both the requested locale and selected fallback are missing. Go maps have no insertion order, so the lexically first allowed locale is selected. This differs deliberately from PHP's first-inserted locale.

### Customize fallbacks

Set a callback to log a missing translation or contact another service:

```go
cfg.MissingKey = func(ctx context.Context, missing translatable.MissingTranslation) (*string, error) {
    slog.WarnContext(ctx, "Missing model translation",
        "key", missing.Key,
        "locale", missing.Locale,
        "fallback_locale", missing.FallbackLocale,
    )
    return nil, nil
}
```

The callback receives the actual custom model, key, requested locale, selected locale and fallback value. It runs only when another locale was selected, matching the PHP implementation. Return a non-nil string pointer to replace the displayed value. Returning nil or an error preserves the fallback. Callback panics are not caught.

### Disabling fallbacks on a per model basis

Implement `UseTranslationFallback() bool` returning false to disable fallback for `GetAttribute`. An explicit `GetTranslation` call still honors its boolean argument.

### Null and empty values

Null and empty strings are filtered by default. Set `AllowNull` or `AllowEmptyString` to retain them. An allowed null or empty requested value prevents fallback. Zero and false are valid values. `HasTranslation` never counts null as present.

A missing translation returns an empty string, or nil when null is allowed or the underlying base column is nil. Filtered values disappear when a setter rewrites that locale map, matching PHP's read-filter-then-write behavior.
