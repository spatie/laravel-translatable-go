---
title: Querying translations
weight: 5
---

Store translations in JSON columns so the database can query individual locales. Use the framework's JSON selector syntax directly:

```go
items, err := model.Query[models.NewsItem]().
    WhereEq("name->en", "Name in English").
    Get(ctx)
```

If you want records based on locales, use `WhereLocale` and `WhereLocales` as native model scopes:

```go
items, err := model.Query[models.NewsItem]().
    Scope(translatable.WhereLocales[models.NewsItem]("name", []string{"en", "nl"})).
    Get(ctx)
```

`WhereLocale[models.NewsItem]("name", "en")` selects a non-null English value. `WhereLocales` selects English or Dutch. Raw empty strings count, independently of read-side filtering.

To query records based on a locale's value, use `WhereJSONContainsLocale` or `WhereJSONContainsLocales`:

```go
items, err := model.Query[models.NewsItem]().
    Scope(translatable.WhereJSONContainsLocale[models.NewsItem](
        "name", "en", "Name in%", "like",
    )).
    Get(ctx)
```

The last argument is the comparison operator. Empty means `=`. Values are native Go values bound by the query builder. Numeric comparisons stay numeric.

To search for a partial value in one or more translated columns across locales, use `WhereTranslationLike`:

```go
items, err := model.Query[models.NewsItem]().
    WhereEq("published", true).
    Scope(translatable.WhereTranslationLike[models.NewsItem](
        []string{"name", "meta->description"}, "news", []string{"en", "nl"},
        *translatable.From(ctx),
    )).
    OrderBy("id").Limit(20).Get(ctx)
```

The scope matches any requested column and locale, grouped so it can be combined with other constraints. It searches translated values, not locale keys. Filters execute in SQL before pagination.

When locales are nil, search uses `Config.Locales`, falling back to `Config.Locale`, then `en`. Explicit locales override these defaults. Passing an empty columns slice or a non-nil empty locales slice matches no records. Locale-presence and comparison scopes also match no records for an empty locale list.

Search uses Laravel's case-insensitive `WhereLike`. Unicode case conversion depends on the database and collation. SQLite's built-in case folding only converts ASCII characters. Non-ASCII values can still be searched, but their case must match on SQLite.

Search values are bound as parameters and wrapped in `%` wildcards. `%` and `_` in the search retain their SQL LIKE wildcard meaning. An empty search matches non-null translated values. Columns, operators and locale selectors use Laravel's grammar. Keep column and locale identifiers application-defined, not arbitrary request input. Ordinary tags such as `pt-BR` work, but path syntax in a locale changes the selector.
