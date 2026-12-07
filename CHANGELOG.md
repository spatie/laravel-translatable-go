# Changelog

## v0.1.2

- Document nullable JSON column adapters and verify SQL NULL round trips.
- Read the current locale from the request context with `WithLocale`.
- Preserve stored locale order for JSON text attributes when reading, writing, and choosing a fallback.
- Test shared JSON columns against the PHP package, including live round trips.

## v0.1.1

- Add `ForModel(ctx, model)` to create translation views with application-scoped settings.
- Document model-owned convenience methods and retain explicit configuration through `For`.

## v0.1.0

Initial Go port of Spatie's Laravel Translatable. Includes JSON-backed application-owned models, nested paths, locale fallback, model mutators and accessors, translation events, native SQL model scopes, factory helpers and PHP-structured documentation.

Go locale lists and fallback-any selection use lexical order rather than PHP insertion order. The package does not intercept Go struct property access. Read and write translations through an explicit model view. Database drivers remain application-selected.
