# JSON-backed model translations for Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-translatable-go?style=flat-square)](https://github.com/spatie/laravel-translatable-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-translatable-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-translatable-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-translatable-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-translatable-go)

This package makes Laravel Go models translatable. Translations are stored as JSON. There is no extra table needed to hold them. Your application owns its models and chooses the JSON columns exposed to the package.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-translatable-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-translatable-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-translatable-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-translatable-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ translatable.New() },
    }
}
```

Implement the three-method `translatable.Model` interface on your model. See the complete model in [installation and setup](docs/installation-setup.md).

## Usage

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

name, err := translations.GetTranslation(ctx, "name", "nl", false)
```

Use a request, job, listener or command context for mutations. Setters dispatch `TranslationHasBeenSetEvent` through Laravel but do not save your model. Nested keys such as `meta->description` preserve sibling JSON fields. `GetTranslations`, `SetTranslations`, `ReplaceTranslations` and the removal methods work with locale maps.

Configure defaults with `New(func(cfg *translatable.Config) { cfg.Locale = "nl" })`. Callbacks override environment defaults. Models can customize fallback policy, accessors and mutators through optional interfaces. Unlike PHP's insertion-ordered arrays, locale lists and fallback-any selection use lexical order in Go.

Query translations before pagination using native model scopes:

```go
items, err := model.Query[NewsItem]().
    Scope(translatable.WhereTranslationLike[NewsItem](
        []string{"name"}, "news", []string{"en", "nl"}, *translatable.From(ctx),
    )).
    Get(ctx)
```

See the [documentation](https://spatie.be/docs/laravel-translatable-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Postcardware

You're free to use this package. If it makes it to production, we'd appreciate a postcard from your hometown. Our address is Spatie, Kruikstraat 22, 2018 Antwerp, Belgium. We publish received postcards on [our postcard wall](https://spatie.be/open-source/postcards).

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-translatable-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
