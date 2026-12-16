# JSON-backed model translations for Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-translatable-go?style=flat-square)](https://github.com/spatie/laravel-translatable-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-translatable-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-translatable-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-translatable-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-translatable-go)

This package makes Laravel Go models translatable. Translations are stored as JSON. There is no extra table needed to hold them.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-translatable-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-translatable-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.4.0`.

```sh
go get github.com/spatie/laravel-translatable-go@v0.1.3
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
	"github.com/spatie/laravel-translatable-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{translatable.New()},
	}
}
```

Implement the three-method `translatable.Model` interface on your model. See the complete model in [installation and setup](docs/installation-setup.md).

## Usage

```go
func translate(ctx context.Context, newsItem *NewsItem) error {
	translations := translatable.ForModel(ctx, newsItem)
	if err := translations.SetTranslations(ctx, "name", map[string]any{
		"en": "Name in English",
		"nl": "Naam in het Nederlands",
	}); err != nil {
		return err
	}
	return model.Save(ctx, newsItem)
}
```

Import `context`, `github.com/spatie/laravel-translatable-go` and `go.laravel.com/model`. `NewsItem` is your application model. To read Dutch without fallback, call `translatable.ForModel(ctx, newsItem).GetTranslation(ctx, "name", "nl", false)` and check its returned error.

Use `GetAttribute` to read the current locale, or `UsingLocale("nl")` to change the locale for one translation view. Setters change the model in memory, so don't forget to save it.

Query translations before pagination using native model scopes:

```go
func searchNews(ctx context.Context) ([]NewsItem, error) {
	return model.Query[NewsItem]().
		Scope(translatable.WhereTranslationLike[NewsItem](
			[]string{"name"}, "news", []string{"en", "nl"}, *translatable.From(ctx),
		)).
		Get(ctx)
}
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
