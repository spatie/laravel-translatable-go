---
title: Replacing translations
weight: 3
---

You can replace all translations for a single key using `ReplaceTranslations`:

```go
if err := translations.SetTranslations(ctx, "name", map[string]any{
    "en": "Hello", "es": "Hola",
}); err != nil {
    return err
}

if err := translations.ReplaceTranslations(ctx, "name", map[string]any{
    "en": "Hello",
}); err != nil {
    return err
}
```

The second operation leaves only English. `SetTranslations` merges, while `ReplaceTranslations` removes the old locales first. Mutators and events run during replacement. Check the error, then save your model. Earlier in-memory changes remain if a later operation fails.
