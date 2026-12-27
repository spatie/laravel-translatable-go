---
title: Installation & setup
weight: 4
---

## Upgrading to v0.1.5

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go modules:

```sh
go get github.com/spatie/laravel-translatable-go@v0.1.5
```

Add the package explicitly in `bootstrap/app.go`:

```go
func Options() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{
		translatable.New(func(cfg *translatable.Config) {
			cfg.Locale = "en"
			cfg.FallbackLocale = "en"
		}),
	}}
}
```

Import `github.com/spatie/laravel-translatable-go` and alias `go.laravel.com` as `laravel`.

## Making a model translatable

The required steps to make a model translatable are:

- Implement `translatable.Model` on your application-owned struct.
- Declare the translatable column names or nested paths in `TranslatableAttributes`.
- Store these attributes in JSON columns in your database.

Here's an example of a prepared model:

```go
package models

import (
	"fmt"
	"go.laravel.com/db"
)

type NewsItem struct {
	ID   int64        `json:"id"`
	Name db.JSON[any] `json:"name"`
	Meta db.JSON[any] `json:"meta"`
}

func (*NewsItem) TranslatableAttributes() []string {
	return []string{"name", "meta->description"}
}

func (n *NewsItem) TranslationAttribute(column string) (any, error) {
	switch column {
	case "name":
		return n.Name.V, nil
	case "meta":
		return n.Meta.V, nil
	default:
		return nil, fmt.Errorf("unknown JSON column %s", column)
	}
}

func (n *NewsItem) SetTranslationAttribute(column string, value any) error {
	switch column {
	case "name":
		n.Name.V = value
	case "meta":
		n.Meta.V = value
	default:
		return fmt.Errorf("unknown JSON column %s", column)
	}
	return nil
}
```

Create the `news_items` table in your application's migrations with `table.ID()`, `table.JSON("name")` and `table.JSON("meta")`. Use `model.Create(ctx, &newsItem)` for a new model and `model.Save(ctx, &newsItem)` for an existing model. No package-owned model or migration is required.

The adapter receives base column names, even for nested paths such as `meta->description`. Use `map[string]any` for JSON objects and `[]any` for lists.

### Nullable columns

A `db.JSON[any]` field can't load a SQL `NULL`, and it saves a nil value as the JSON text `null`. Declare a nullable column as `*db.JSON[any]` and map nil to a nil pointer, so the model loads rows whose column is `NULL` and `ForgetTranslations(ctx, "name", true)` saves `NULL`, as the PHP package does:

```go
type NewsItem struct {
	ID   int64         `json:"id"`
	Name *db.JSON[any] `json:"name"`
}

func (n *NewsItem) TranslationAttribute(column string) (any, error) {
	if n.Name == nil {
		return nil, nil
	}
	return n.Name.V, nil
}

func (n *NewsItem) SetTranslationAttribute(column string, value any) error {
	if value == nil {
		n.Name = nil
		return nil
	}
	n.Name = &db.JSON[any]{V: value}
	return nil
}
```

Create the column with `table.JSON("name").Nullable()`.

### Keeping the stored locale order

PHP keeps the locales of a translation in the order they are stored. To get the same order for `FallbackAny`, `TranslatedLocales` and `Locales`, and to keep it when writing, store the column as JSON text with `jsontext.Value` from `encoding/json/jsontext`. `SetTranslationAttribute` then receives a `jsontext.Value` for columns that already hold one, and a decoded value otherwise:

```go
type NewsItem struct {
	ID   int64                    `json:"id"`
	Name *db.JSON[jsontext.Value] `json:"name"`
}

func (n *NewsItem) TranslationAttribute(column string) (any, error) {
	if n.Name == nil {
		return nil, nil
	}
	return n.Name.V, nil
}

func (n *NewsItem) SetTranslationAttribute(column string, value any) error {
	if value == nil {
		n.Name = nil
		return nil
	}
	text, ok := value.(jsontext.Value)
	if !ok {
		data, err := json.Marshal(value, json.Deterministic(true))
		if err != nil {
			return err
		}
		text = data
	}
	n.Name = &db.JSON[jsontext.Value]{V: text}
	return nil
}
```

New locales are added after the stored ones. MySQL and PostgreSQL's `jsonb` reorder object keys when they store them, so there PHP and Go both read the order of the database.

## Configuration

The default locale and fallback come from `APP_LOCALE` and `APP_FALLBACK_LOCALE`, both English by default. Configuration callbacks override environment settings.

Use `translatable.ForModel(ctx, &newsItem)` to work with your model and the application's settings. `UsingLocale("nl")` changes the locale for that view, not for the whole application. See [handling missing translations](basic-usage/handling-missing-translations.md) to customize fallback behavior.
