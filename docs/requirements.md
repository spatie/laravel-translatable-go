---
title: Requirements
weight: 3
---

This package requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

Translations use JSON columns. Register the database driver in your application. The package does not select a production database driver. Its test suite exercises persistence and queries with real SQLite. Laravel's query builder also supports MySQL, MariaDB and PostgreSQL, but those backends are not verified by this package's CI.

No external binary is required. SQLite's default case conversion is ASCII-only.
