---
title: Getting and setting translations
weight: 1
---

First, prepare your model as instructed in [the installation instructions](../installation-setup.md).

## Setting a translation

The easiest way to set a translation for the current locale is to use `SetAttribute`. Given that `name` is a translatable attribute:

```go
func setName(ctx context.Context, newsItem *NewsItem) error {
	translations := translatable.ForModel(ctx, newsItem)
	if err := translations.SetAttribute(ctx, "name", "New translation"); err != nil {
		return err
	}
	return model.Save(ctx, newsItem)
}
```

To actually save the translation, don't forget to save your model.

You can immediately set translations when creating a model:

```go
func createNewsItem(ctx context.Context) error {
	newsItem := NewsItem{Name: db.NewJSON[any](map[string]any{
		"en": "Name in English",
		"nl": "Naam in het Nederlands",
	})}
	return model.Create(ctx, &newsItem)
}
```

To set a translation for a specific locale, use `SetTranslation`:

```go
func setDutchName(ctx context.Context, newsItem *NewsItem) error {
	translations := translatable.ForModel(ctx, newsItem)
	if err := translations.SetTranslation(ctx, "name", "nl", "Naam in het Nederlands"); err != nil {
		return err
	}
	return model.Save(ctx, newsItem)
}
```

You can set translations for multiple languages with `SetTranslations`:

```go
func setNames(ctx context.Context, newsItem *NewsItem) error {
	translations := translatable.ForModel(ctx, newsItem)
	if err := translations.SetTranslations(ctx, "name", map[string]any{
		"en": "Hello", "es": "Hola",
	}); err != nil {
		return err
	}
	return model.Save(ctx, newsItem)
}
```

This merges the given locales with existing translations.

## Getting a translation

Use `GetAttribute` to get a translation for the current locale:

```go
func currentName(ctx context.Context, newsItem *NewsItem) (any, error) {
	return translatable.ForModel(ctx, newsItem).GetAttribute(ctx, "name")
}
```

For a specific locale, use `GetTranslation`. The last argument determines whether a fallback is allowed:

```go
func dutchName(ctx context.Context, newsItem *NewsItem) (any, error) {
	return translatable.ForModel(ctx, newsItem).GetTranslation(ctx, "name", "nl", true)
}
```

Go does not intercept ordinary struct field access. Use `UsingLocale("nl")` to change the current locale of a translation view.

PHP applications usually change the application locale for each request. In Go, pass the locale with the request context instead. `ForModel` uses the locale that `translatable.WithLocale` adds to the context, for example in a middleware:

```go
func SetLocale(r *web.Request, next web.Next) *web.Response {
	locale := r.Header.Get("X-Locale")
	return next(r.WithContext(translatable.WithLocale(r, locale)))
}
```

An empty locale keeps the configured one, and `UsingLocale` still overrides the locale of a single view.

### Getting all translations

You can get all translations for an attribute with `GetTranslations`:

```go
func allNames(ctx context.Context, newsItem *NewsItem) (map[string]any, error) {
	return translatable.ForModel(ctx, newsItem).GetTranslations("name", nil)
}
```

Pass `[]string{"en", "fr"}` instead of nil to get only those locales. `AllTranslations(nil)` returns translations for every translatable attribute.

### Get locales that a model has

Use `Locales()` to get all locales present on a model, or `TranslatedLocales("name")` for a single attribute. Go returns locales in alphabetical order.
