---
title: Introduction
weight: 1
---

This package makes Laravel Go models translatable. Translations are stored as JSON. There is no extra table needed to hold them.

Once your model implements `translatable.Model`, you can do these things:

```go
translations := translatable.For(&newsItem, *translatable.From(ctx))
if err := translations.SetTranslation(ctx, "name", "en", "Name in English"); err != nil {
    return err
}
if err := translations.SetTranslation(ctx, "name", "nl", "Naam in het Nederlands"); err != nil {
    return err
}
if err := model.Save(ctx, &newsItem); err != nil {
    return err
}
name, err := translations.GetAttribute(ctx, "name")
dutch, err := translations.GetTranslation(ctx, "name", "nl", false)
```

Start with [installation and setup](installation-setup.md), then read [getting and setting translations](basic-usage/getting-and-settings-translations.md).
