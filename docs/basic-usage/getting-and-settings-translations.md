---
title: Getting and setting translations
weight: 1
---

First, prepare your model as instructed in [the installation instructions](../installation-setup.md).

## Setting a translation

The easiest way to set a translation for the current locale is to use `SetAttribute`:

```go
translations := translatable.For(&newsItem, *translatable.From(ctx)).UsingLocale("nl")
if err := translations.SetAttribute(ctx, "name", "Nieuwe vertaling"); err != nil {
    return err
}
```

To actually save the translation, don't forget to save your model:

```go
if err := model.Save(ctx, &newsItem); err != nil {
    return err
}
```

You can immediately set translations when creating a model:

```go
newsItem := models.NewsItem{
    Name: db.NewJSON[any](map[string]any{
        "en": "Name in English",
        "nl": "Naam in het Nederlands",
    }),
}
if err := model.Create(ctx, &newsItem); err != nil {
    return err
}
```

Direct struct initialization stores raw values without translation mutators or translation-set events. Use the setter before `model.Create` when you need those hooks.

For a specific locale, use `SetTranslation(ctx, "name", "en", "Hello")`. To set multiple languages, use `SetTranslations(ctx, "name", map[string]any{"en": "Hello", "es": "Hola"})`. Check the returned error before saving.

`SetTranslations` merges locales. An empty map clears the field. `SetAttribute` treats a `map[string]any` as a locale map. A scalar or nonempty `[]any` is a value for the current locale. An empty `[]any` clears translations. To store an object as one locale's value, call `SetTranslation` explicitly.

## Getting a translation

Use `GetAttribute(ctx, "name")` for the current locale or `GetTranslation(ctx, "name", "nl", true)` for an explicit locale. The boolean allows fallback. Pass false to request an exact locale. Go does not intercept ordinary struct field access and does not duplicate PHP's `translate` aliases.

### Getting all translations

`GetTranslations("name", nil)` returns all raw values that pass null/empty filtering. Pass `[]string{"en", "fr"}` as the second argument to select languages. A non-nil empty slice selects no languages.

`AllTranslations(nil)` returns maps for every translatable attribute. Accessors are not applied to these raw maps. Maps are shallow copies, so nested object/list values still refer to the model's values. Treat returned nested values as read-only, or copy them before editing.

### Get locales that a model has

`Locales()` returns the sorted union of locales across attributes. `TranslatedLocales("name")` returns the sorted locales for one attribute. `HasTranslation("name", "nl")` checks an exact locale without fallback, excluding null even when null reads are enabled. An empty locale in `HasTranslation` uses the current locale.

### Nested JSON fields

Declare `meta->description` in `TranslatableAttributes`. Use that complete key in getters and setters. Nested writes preserve sibling fields, including clearing a nested locale map.

### Custom accessors and mutators

Implement optional interfaces on your model:

```go
func (n *NewsItem) MutateTranslation(ctx context.Context, key, locale string, value any) (any, error) {
    if text, ok := value.(string); ok {
        return strings.TrimSpace(text), nil
    }
    return value, nil
}

func (n *NewsItem) AccessTranslation(key string, value any) (any, error) {
    return value, nil
}
```

Mutators run before storage and events. An error rejects that value. Accessors run on single-value reads and presentation serialization, not raw persistence. They can read other model fields. Bulk mutations run in lexical locale order and are not atomic. Earlier changes remain if a later hook fails. Models and views are not safe for concurrent mutation without application synchronization.
