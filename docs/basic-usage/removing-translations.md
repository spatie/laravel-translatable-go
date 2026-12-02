---
title: Removing translations
weight: 2
---

You can forget a translation for a specific field using `ForgetTranslation`:

```go
if err := translations.ForgetTranslation(ctx, "name", "nl"); err != nil {
    return err
}
```

You can forget all translations for a specific locale with `ForgetAllTranslations(ctx, "nl")`. Use `ForgetTranslations(ctx, "name", false)` to remove all allowed locales for a field. Passing true writes JSON null after removal. Use `SetTranslations(ctx, "name", nil)` to unconditionally clear even values currently excluded by null/empty filtering.

Removing one locale replays setters and events for retained locales, as in PHP. Bulk removal is not atomic. Nested paths preserve sibling fields. Save the edited model with `model.Save(ctx, &newsItem)` afterward.
