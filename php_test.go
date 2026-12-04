package translatable_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/spatie/laravel-translatable-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

type phpFixtures struct {
	Writes map[string]struct {
		Column string  `json:"column"`
		Raw    *string `json:"raw"`
	} `json:"writes"`
	Reads map[string]struct {
		Column string  `json:"column"`
		Raw    *string `json:"raw"`
		Cases  []struct {
			Settings struct {
				FallbackLocale   *string `json:"fallback_locale"`
				FallbackAny      bool    `json:"fallback_any"`
				AllowNull        bool    `json:"allow_null"`
				AllowEmptyString bool    `json:"allow_empty_string"`
			} `json:"settings"`
			Translations map[string]any `json:"translations"`
			Locales      []string       `json:"locales"`
			Reads        map[string]struct {
				WithFallback    any  `json:"with_fallback"`
				WithoutFallback any  `json:"without_fallback"`
				Has             bool `json:"has"`
			} `json:"reads"`
		} `json:"cases"`
	} `json:"reads"`
}

type PHPRow struct {
	ID   int64         `json:"id"`
	Name *db.JSON[any] `json:"name"`
	Meta *db.JSON[any] `json:"meta"`
}

func (*PHPRow) TableName() string { return "php_rows" }

func (*PHPRow) TranslatableAttributes() []string { return []string{"name", "meta->description"} }

func (r *PHPRow) column(name string) **db.JSON[any] {
	if name == "meta" {
		return &r.Meta
	}
	return &r.Name
}

func (r *PHPRow) TranslationAttribute(column string) (any, error) {
	if value := *r.column(column); value != nil {
		return value.V, nil
	}
	return nil, nil
}

func (r *PHPRow) SetTranslationAttribute(column string, value any) error {
	if value == nil {
		*r.column(column) = nil
		return nil
	}
	*r.column(column) = &db.JSON[any]{V: value}
	return nil
}

func scanPHPColumn(t *testing.T, raw *string) *db.JSON[any] {
	t.Helper()
	if raw == nil {
		return nil
	}
	var column db.JSON[any]
	check(t, column.Scan(*raw))
	return &column
}

func loadPHPFixtures(t *testing.T) phpFixtures {
	t.Helper()
	data, err := os.ReadFile("testdata/php/translations.json")
	check(t, err)
	var fixtures phpFixtures
	check(t, json.Unmarshal(data, &fixtures))
	return fixtures
}

func TestReadsColumnsWrittenByPHP(t *testing.T) {
	ctx := newPHPRowsApp(t).Context()
	for fixtureName, fixture := range loadPHPFixtures(t).Reads {
		var name, meta *string
		if fixture.Column == "meta" {
			meta = fixture.Raw
		} else {
			name = fixture.Raw
		}
		result, err := db.Exec(ctx, "insert into php_rows (name, meta) values (?, ?)", name, meta)
		check(t, err)
		id, err := result.LastInsertId()
		check(t, err)
		stored, err := model.Find[PHPRow](ctx, id)
		check(t, err)
		key := "name"
		if fixture.Column == "meta" {
			key = "meta->description"
		}
		for _, test := range fixture.Cases {
			t.Run(fixtureName, func(t *testing.T) {
				row := stored
				cfg := translatable.Config{Locale: "en", FallbackLocale: "en", FallbackAny: test.Settings.FallbackAny, AllowNull: test.Settings.AllowNull, AllowEmptyString: test.Settings.AllowEmptyString}
				if test.Settings.FallbackLocale != nil {
					cfg.FallbackLocale = *test.Settings.FallbackLocale
				}
				view := translatable.For(&row, cfg)
				translations, err := view.GetTranslations(key, nil)
				check(t, err)
				equal(t, translations, test.Translations)
				locales, err := view.TranslatedLocales(key)
				check(t, err)
				equal(t, locales, slices.Sorted(slices.Values(test.Locales)))
				storedOrder := slices.IsSorted(test.Locales)
				for locale, want := range test.Reads {
					got, err := view.GetTranslation(ctx, key, locale, true)
					check(t, err)
					if _, present := test.Translations[locale]; cfg.FallbackAny && !storedOrder && !present {
						t.Logf("PHP falls back to the first stored locale of %v, Go to the lexically first", test.Locales)
					} else {
						equal(t, got, want.WithFallback)
					}
					got, err = view.GetTranslation(ctx, key, locale, false)
					check(t, err)
					equal(t, got, want.WithoutFallback)
					has, err := view.HasTranslation(key, locale)
					check(t, err)
					equal(t, has, want.Has)
				}
			})
		}
	}
}

func emptyAsPHP(value any) any {
	if list, ok := value.([]any); ok && len(list) == 0 {
		return map[string]any{}
	}
	return value
}

func decodePHPColumn(t *testing.T, raw *string) any {
	t.Helper()
	if raw == nil {
		return nil
	}
	var value any
	check(t, json.Unmarshal([]byte(*raw), &value))
	return emptyAsPHP(value)
}

func goWrites(t *testing.T, ctx context.Context) map[string]func(*translatable.Translations) error {
	t.Helper()
	arabic := "بطاقة هدية"
	special := "Tom & Jerry <b>\"quoted\"</b> a/b \\ 🎁\nسطر"
	return map[string]func(*translatable.Translations) error{
		"locales": func(v *translatable.Translations) error {
			return errors.Join(v.SetTranslation(ctx, "name", "en", "Gift card"), v.SetTranslation(ctx, "name", "ar", arabic))
		},
		"special_characters": func(v *translatable.Translations) error { return v.SetTranslation(ctx, "name", "en", special) },
		"empty_string":       func(v *translatable.Translations) error { return v.SetTranslation(ctx, "name", "ar", "") },
		"null_value":         func(v *translatable.Translations) error { return v.SetTranslation(ctx, "name", "en", nil) },
		"list_value":         func(v *translatable.Translations) error { return v.SetAttribute(ctx, "name", []any{"a", "b"}) },
		"map_value": func(v *translatable.Translations) error {
			return v.SetAttribute(ctx, "name", map[string]any{"en": "Gift card", "ar": arabic})
		},
		"cleared": func(v *translatable.Translations) error {
			return errors.Join(v.SetTranslation(ctx, "name", "en", "Gift card"), v.SetTranslations(ctx, "name", nil))
		},
		"forgotten": func(v *translatable.Translations) error {
			return errors.Join(v.SetTranslation(ctx, "name", "en", "Gift card"), v.ForgetTranslation(ctx, "name", "en"))
		},
		"forgotten_as_null": func(v *translatable.Translations) error {
			return errors.Join(v.SetTranslation(ctx, "name", "en", "Gift card"), v.ForgetTranslations(ctx, "name", true))
		},
		"replaced": func(v *translatable.Translations) error {
			return errors.Join(v.SetTranslation(ctx, "name", "en", "Gift card"), v.ReplaceTranslations(ctx, "name", map[string]any{"ar": arabic}))
		},
		"nested": func(v *translatable.Translations) error {
			return v.SetTranslation(ctx, "meta->description", "ar", arabic)
		},
	}
}

func newPHPRowsApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{translatable.New()},
		Drivers:  []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "2026_12_04_000000_create_php_rows", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "php_rows", func(table *schema.Blueprint) {
				table.ID()
				table.JSON("name").Nullable()
				table.JSON("meta").Nullable()
			})
		}}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
}

func storedGoWrites(t *testing.T) map[string]PHPRow {
	t.Helper()
	client := newPHPRowsApp(t)
	ctx := client.Context()
	stored := map[string]PHPRow{}
	for name, write := range goWrites(t, ctx) {
		row := PHPRow{Meta: &db.JSON[any]{V: map[string]any{"sibling": "keep"}}}
		check(t, write(translatable.For(&row, translatable.DefaultConfig())))
		check(t, model.Create(ctx, &row))
		raw, err := db.SelectOne[struct {
			Name *string `db:"name"`
			Meta *string `db:"meta"`
		}](ctx, "select name, meta from php_rows where id = ?", row.ID)
		check(t, err)
		stored[name] = PHPRow{ID: row.ID, Name: rawColumn(raw.Name), Meta: rawColumn(raw.Meta)}
	}
	return stored
}

func rawColumn(raw *string) *db.JSON[any] {
	if raw == nil {
		return nil
	}
	return &db.JSON[any]{V: *raw}
}

func rawText(column *db.JSON[any]) *string {
	if column == nil {
		return nil
	}
	text := column.V.(string)
	return &text
}

func TestWritesColumnsAsPHPDoes(t *testing.T) {
	fixtures := loadPHPFixtures(t)
	stored := storedGoWrites(t)
	equal(t, len(stored), len(fixtures.Writes))
	for name, want := range fixtures.Writes {
		t.Run(name, func(t *testing.T) {
			row := stored[name]
			got := rawText(*row.column(want.Column))
			equal(t, decodePHPColumn(t, got), decodePHPColumn(t, want.Raw))
			if value, ok := decodePHPColumn(t, want.Raw).(map[string]any); ok && len(value) == 1 && name != "nested" {
				equal(t, *got, *want.Raw)
			}
		})
	}
}

func TestPHPReadsColumnsWrittenByGo(t *testing.T) {
	autoload := os.Getenv("TRANSLATABLE_PHP_AUTOLOAD")
	if autoload == "" {
		t.Skip("set TRANSLATABLE_PHP_AUTOLOAD to a vendor/autoload.php that includes spatie/laravel-translatable")
	}
	rows := map[string]map[string]*string{}
	for name, row := range storedGoWrites(t) {
		rows[name] = map[string]*string{"name": rawText(row.Name), "meta": rawText(row.Meta)}
	}
	input, err := json.Marshal(rows)
	check(t, err)
	command := exec.CommandContext(t.Context(), "php", "testdata/php/translations.php", "roundtrip")
	command.Env = append(os.Environ(), "TRANSLATABLE_PHP_AUTOLOAD="+autoload)
	command.Stdin = bytes.NewReader(input)
	output, err := command.Output()
	check(t, err)
	var results map[string]struct {
		Name        map[string]any `json:"name"`
		Description map[string]any `json:"description"`
		Written     string         `json:"written"`
	}
	check(t, json.Unmarshal(output, &results))
	equal(t, len(results), len(rows))
	for name, result := range results {
		t.Run(name, func(t *testing.T) {
			row := PHPRow{}
			row.Name = scanPHPColumn(t, rows[name]["name"])
			row.Meta = scanPHPColumn(t, rows[name]["meta"])
			view := translatable.For(&row, translatable.DefaultConfig())
			translations, err := view.GetTranslations("name", nil)
			check(t, err)
			translations["fr"] = "Carte cadeau"
			equal(t, result.Name, translations)
			description, err := view.GetTranslations("meta->description", nil)
			check(t, err)
			equal(t, result.Description, description)
			row.Name = scanPHPColumn(t, &result.Written)
			translations, err = view.GetTranslations("name", nil)
			check(t, err)
			equal(t, translations, result.Name)
		})
	}
}
