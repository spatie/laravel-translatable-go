// Package translatable provides JSON-backed translations on application-owned models.
package translatable

import (
	"context"
	"strings"

	laravel "go.laravel.com"
)

// Config controls translation reads. Treat it as immutable after application startup.
type Config struct {
	Locale           string
	FallbackLocale   string
	FallbackAny      bool
	AllowNull        bool
	AllowEmptyString bool
	Locales          []string
	MissingKey       func(context.Context, MissingTranslation) (*string, error)
}

// DefaultConfig returns the same defaults as an unconfigured package registration.
func DefaultConfig() Config { return Config{Locale: "en", FallbackLocale: "en"} }

// MissingTranslation describes a read that selected another locale.
type MissingTranslation struct {
	Model                       Model
	Key, Locale, FallbackLocale string
	FallbackTranslation         any
}

// Package installs application-scoped translation settings.
type Package struct{ configure []func(*Config) }

// New applies callbacks after environment defaults on every registration.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs a fresh configuration without retaining state across applications.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Locale:           env.String("APP_LOCALE", "en"),
		FallbackLocale:   env.String("TRANSLATABLE_FALLBACK_LOCALE", env.String("APP_FALLBACK_LOCALE", "en")),
		FallbackAny:      env.Bool("TRANSLATABLE_FALLBACK_ANY", false),
		AllowNull:        env.Bool("TRANSLATABLE_ALLOW_NULL", false),
		AllowEmptyString: env.Bool("TRANSLATABLE_ALLOW_EMPTY_STRING", false),
	}
	for locale := range strings.SplitSeq(env.String("TRANSLATABLE_LOCALES", ""), ",") {
		if locale = strings.TrimSpace(locale); locale != "" {
			cfg.Locales = append(cfg.Locales, locale)
		}
	}
	for _, configure := range p.configure {
		configure(&cfg)
	}
	cfg.Locales = append([]string(nil), cfg.Locales...)
	app.Services(&cfg)
	return nil
}

// From returns the configuration installed in ctx's Laravel application.
func From(ctx context.Context) *Config { return laravel.ServicesOf[*Config](ctx) }

var _ laravel.Package = (*Package)(nil)
