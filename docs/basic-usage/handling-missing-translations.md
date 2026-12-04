---
title: Handling missing translations
weight: 7
---

Sometimes your model doesn't have a requested translation. Using fallback functionality, you can decide what should happen. Configure it through the package's `New` callback or a view-specific `Config`.

### Falling back to a specific locale

```go
func frenchFallback() *translatable.Package {
	return translatable.New(func(cfg *translatable.Config) {
		cfg.FallbackLocale = "fr"
	})
}
```

This overrides the application's fallback locale. Pass false to the last argument of `GetTranslation` when you don't want a fallback.

### Fallback locale per model

If the fallback locale differs between models, define `TranslationFallbackLocale() string` on your model.

### Falling back to any locale

Set `cfg.FallbackAny = true` to return another translation when both the requested locale and selected fallback are missing. As in PHP, the first stored locale is selected when your model exposes the column as JSON text, as described in [keeping the stored locale order](../installation-setup.md#keeping-the-stored-locale-order). Go maps have no insertion order, so for other models the lexically first allowed locale is selected.

### Customize fallbacks

Set a callback to log a missing translation or contact another service:

```go
func logMissingTranslations() *translatable.Package {
	return translatable.New(func(cfg *translatable.Config) {
		cfg.MissingKey = func(ctx context.Context, missing translatable.MissingTranslation) (*string, error) {
			slog.WarnContext(ctx, "Missing model translation",
				"key", missing.Key,
				"locale", missing.Locale,
				"fallback_locale", missing.FallbackLocale,
			)
			return nil, nil
		}
	})
}
```

The callback receives the model, key, requested locale and fallback information. Return a string pointer to use a different fallback translation. Returning nil or an error keeps the fallback.

### Disabling fallbacks on a per model basis

Implement `UseTranslationFallback() bool` returning false to disable fallback for `GetAttribute`. An explicit `GetTranslation` call still honors its boolean argument.
