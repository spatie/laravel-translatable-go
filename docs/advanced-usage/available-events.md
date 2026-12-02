---
title: Available events
weight: 1
---

Right after calling `SetTranslation`, a `translatable.TranslationHasBeenSetEvent` is dispatched through Laravel's event system. It contains the actual model and the key, locale, old value and new stored value:

```go
type TranslationHasBeenSetEvent struct {
    Model              Model
    Key, Locale        string
    OldValue, NewValue any
}
```

Register listeners in your application's options:

```go
Listeners: []laravel.Listener{
    laravel.Listen(func(ctx context.Context, e translatable.TranslationHasBeenSetEvent) error {
        slog.InfoContext(ctx, "Translation changed", "key", e.Key, "locale", e.Locale)
        return nil
    }),
},
```

A missing or null previous value is represented by an empty string. The new value has already passed the model's mutator. Bulk setters dispatch once per locale. Clearing an empty map does not dispatch. Removing a locale replays setters and events for retained locales.

Setters require an application context. Listener failures propagate and leave the model changed in memory. Events describe translation assignments, not database saves. Save the model explicitly afterward. Models remain live pointers in events, as in PHP. Copy any values you need for deferred work. No jobs are provided or required by this package.
