---
title: Usage with factories
weight: 1
---

A small helper for making translations is available for factories and ordinary application code:

```go
english, err := translatable.FactoryTranslations([]string{"en"}, "English")
repeated, err := translatable.FactoryTranslations([]string{"en", "nl"}, "English")
bilingual, err := translatable.FactoryTranslations([]string{"en", "nl"}, []any{"English", "Dutch"})
```

The helper repeats scalar or object values for every locale. A `[]any` supplies one value per locale. Different list lengths return an error. Duplicate locales retain the last supplied value. Repeated objects share their Go map value, so copy before mutating one locale independently.

## In a factory

Use the helper in a native factory definition or state:

```go
var NewsItems = factory.New(func(f *factory.Faker) models.NewsItem {
    names, err := translatable.FactoryTranslations([]string{"en", "nl"}, "News")
    if err != nil {
        panic(err)
    }
    return models.NewsItem{Name: db.NewJSON[any](names)}
})
```

Import `go.laravel.com/factory` and your own models package. The fixed scalar example cannot have a length mismatch. For dynamic lists, validate the returned error before creating a factory state. The helper prepares raw storage and does not dispatch translation-set events or invoke translation mutators. Native model creation hooks still run when you persist the model.
