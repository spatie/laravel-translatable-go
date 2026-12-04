---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

The fixtures in `testdata/php/translations.json` are written by `spatie/laravel-translatable` itself. Run `composer install` in `testdata/php`, then `php testdata/php/translations.php > testdata/php/translations.json` to regenerate them. Set `TRANSLATABLE_PHP_AUTOLOAD` to that `vendor/autoload.php` to also let PHP read the columns the Go tests write.
