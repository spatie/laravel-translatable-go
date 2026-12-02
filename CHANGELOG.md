# Changelog

## v0.1.0

Initial Go port of Spatie's Laravel Translatable. Includes JSON-backed application-owned models, nested paths, locale fallback, model mutators and accessors, translation events, native SQL model scopes, factory helpers and PHP-structured documentation.

Go locale lists and fallback-any selection use lexical order rather than PHP insertion order. The package does not intercept Go struct property access. Read and write translations through an explicit model view. Database drivers remain application-selected.
