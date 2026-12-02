---
title: Customize the toArray method
weight: 1
---

The native model serializer includes raw locale maps. Keep those raw values for persistence. To customize what is returned for translatable attributes, use a presentation map:

```go
translations := translatable.For(&newsItem, *translatable.From(ctx)).UsingLocale("nl")
attributes, err := translations.ToArray(ctx, true)
if err != nil {
    return err
}
return web.JSON(attributes)
```

Passing true replaces translation maps with current-locale values. Passing false keeps all filtered locales and applies the model's `AccessTranslation` accessor to each value. Nested siblings and ordinary serialized fields are preserved. Attributes omitted by the model's JSON serialization are not added back.

Customize the returned map in application code, or expose your own presentation function shared by your models. Go has no `toArray` override. Never persist a localized presentation map, because it discards other locales. The model's raw fields are unchanged by presentation serialization.
