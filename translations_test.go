package translatable_test

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/spatie/laravel-translatable-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/eventtest"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

type NewsItem struct {
	ID        int64        `json:"id"`
	Name      db.JSON[any] `json:"name"`
	Meta      db.JSON[any] `json:"meta"`
	Published bool         `json:"published"`
}

func (*NewsItem) TranslatableAttributes() []string {
	return []string{"name", "meta->description", "name"}
}
func (n *NewsItem) TranslationAttribute(column string) (any, error) {
	switch column {
	case "name":
		return n.Name.V, nil
	case "meta":
		return n.Meta.V, nil
	}
	return nil, fmt.Errorf("unknown JSON column %s", column)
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

func newApp(t testing.TB, pkg laravel.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Drivers:  []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "2026_12_02_000000_create_news_items", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "news_items", func(table *schema.Blueprint) {
				table.ID()
				table.JSON("name")
				table.JSON("meta")
				table.Boolean("published")
			})
		}}},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/translation", func(r *web.Request) *web.Response {
				n := NewsItem{Name: db.NewJSON[any](map[string]any{"en": "Hello", "nl": "Hallo", "fr": "Bonjour"})}
				value, err := translatable.ForModel(r, &n).GetAttribute(r, "name")
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(value.(string))
			})
		}},
	}, with...)
}

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func equal(t testing.TB, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApplicationConfigurationAndIsolation(t *testing.T) {
	pkg := translatable.New()
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"APP_LOCALE": "nl"}))
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"APP_LOCALE": "fr"}))
	first.Get("/translation").AssertOK().AssertSee("Hallo")
	second.Get("/translation").AssertOK().AssertSee("Bonjour")
	newApp(t, translatable.New(func(c *translatable.Config) { c.Locale = "en" }), laraveltest.Env(map[string]string{"APP_LOCALE": "nl"})).Get("/translation").AssertOK().AssertSee("Hello")
	defaults := newApp(t, pkg)
	defaults.Get("/translation").AssertOK().AssertSee("Hello")
	equal(t, translatable.From(defaults.Context()).FallbackLocale, "en")
	env := newApp(t, pkg, laraveltest.Env(map[string]string{"APP_FALLBACK_LOCALE": "nl", "TRANSLATABLE_FALLBACK_LOCALE": "fr", "TRANSLATABLE_FALLBACK_ANY": "true", "TRANSLATABLE_ALLOW_NULL": "true", "TRANSLATABLE_ALLOW_EMPTY_STRING": "true", "TRANSLATABLE_LOCALES": " nl, fr, "}))
	cfg := translatable.From(env.Context())
	equal(t, cfg.FallbackLocale, "fr")
	equal(t, cfg.Locales, []string{"nl", "fr"})
	if !cfg.FallbackAny || !cfg.AllowNull || !cfg.AllowEmptyString {
		t.Fatal("boolean environment settings ignored")
	}
	_, err := laravel.New(laravel.Options{Config: laraveltest.Config(), Env: config.NewEnv(map[string]string{"TRANSLATABLE_ALLOW_NULL": "maybe"}), Packages: []laravel.Package{pkg}})
	if err == nil {
		t.Fatal("invalid boolean should reject startup")
	}
}

func TestPersistenceNestedTranslationsAndPresentation(t *testing.T) {
	client := newApp(t, translatable.New(), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	events := eventtest.New(client)
	n := NewsItem{Meta: db.NewJSON[any](map[string]any{"sibling": "keep"})}
	view := translatable.ForModel(ctx, &n).UsingLocale("nl")
	check(t, view.SetAttribute(ctx, "name", "Hallo"))
	check(t, view.SetTranslation(ctx, "name", "en", "Hello 世界"))
	check(t, view.SetTranslation(ctx, "meta->description", "en", []any{"a", "b"}))
	check(t, model.Create(ctx, &n))
	loaded, err := model.Find[NewsItem](ctx, n.ID)
	check(t, err)
	read := translatable.For(&loaded, translatable.DefaultConfig()).UsingLocale("nl")
	got, err := read.GetAttribute(ctx, "name")
	check(t, err)
	equal(t, got, "Hallo")
	got, err = read.GetTranslation(ctx, "name", "en", false)
	check(t, err)
	equal(t, got, "Hello 世界")
	got, err = read.GetTranslation(ctx, "meta->description", "en", false)
	check(t, err)
	equal(t, got, []any{"a", "b"})
	events.AssertDispatched[translatable.TranslationHasBeenSetEvent](func(e translatable.TranslationHasBeenSetEvent) bool {
		return e.Model == &n && e.Key == "name" && e.Locale == "en" && e.OldValue == "" && e.NewValue == "Hello 世界"
	})
	locales, err := read.Locales()
	check(t, err)
	equal(t, locales, []string{"en", "nl"})
	equal(t, read.Attributes(), []string{"name", "meta->description"})
	all, err := read.AllTranslations([]string{"en"})
	check(t, err)
	equal(t, all["name"], map[string]any{"en": "Hello 世界"})
	presentation, err := read.ToArray(ctx, true)
	check(t, err)
	equal(t, presentation["name"], "Hallo")
	equal(t, presentation["meta"], map[string]any{"description": []any{"a", "b"}, "sibling": "keep"})
	check(t, read.ForgetTranslation(ctx, "name", "nl"))
	check(t, read.ReplaceTranslations(ctx, "name", map[string]any{"es": "Hola"}))
	check(t, read.ForgetTranslations(ctx, "meta->description", true))
	check(t, model.Save(ctx, &loaded))
	loaded, err = model.Find[NewsItem](ctx, loaded.ID)
	check(t, err)
	equal(t, loaded.Name.V, map[string]any{"es": "Hola"})
	equal(t, loaded.Meta.V, map[string]any{"description": nil, "sibling": "keep"})
	check(t, read.ForgetAllTranslations(ctx, "es"))
	present, err := read.HasTranslation("name", "es")
	check(t, err)
	equal(t, present, false)
}

type CustomNews struct {
	NewsItem
	Fallback string `json:"-" db:"-"`
}

func (*CustomNews) TableName() string                   { return "news_items" }
func (n *CustomNews) TranslationFallbackLocale() string { return n.Fallback }
func (*CustomNews) UseTranslationFallback() bool        { return false }
func (*CustomNews) MutateTranslation(_ context.Context, key, locale string, value any) (any, error) {
	if value == "reject" {
		return nil, errors.New("rejected translation")
	}
	if text, ok := value.(string); ok {
		return strings.ToUpper(text), nil
	}
	return value, nil
}
func (*CustomNews) AccessTranslation(_ string, value any) (any, error) {
	if value == nil || value == "" {
		return value, nil
	}
	return fmt.Sprint(value) + "!", nil
}

func TestCustomModelHooksAreUsedByPersistenceAndEvents(t *testing.T) {
	var observed translatable.TranslationHasBeenSetEvent
	client := newApp(t, translatable.New(), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase, laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
		opts.Listeners = []laravel.Listener{laravel.Listen(func(_ context.Context, e translatable.TranslationHasBeenSetEvent) error { observed = e; return nil })}
	}))
	ctx := client.Context()
	n := CustomNews{Fallback: "nl"}
	view := translatable.For(&n, translatable.DefaultConfig()).UsingLocale("fr")
	check(t, view.SetTranslation(ctx, "name", "nl", "hallo"))
	check(t, model.Create(ctx, &n))
	loaded, err := model.Find[CustomNews](ctx, n.ID)
	check(t, err)
	equal(t, loaded.Name.V, map[string]any{"nl": "HALLO"})
	if observed.Model != &n {
		t.Fatal("event lost custom model")
	}
	equal(t, observed.NewValue, "HALLO")
	value, err := view.GetAttribute(ctx, "name")
	check(t, err)
	equal(t, value, "")
	value, err = view.GetTranslation(ctx, "name", "fr", true)
	check(t, err)
	equal(t, value, "HALLO!")
	serialized, err := view.ToArray(ctx, false)
	check(t, err)
	equal(t, serialized["name"], map[string]any{"nl": "HALLO!"})
	if err := view.SetTranslation(ctx, "name", "en", "reject"); err == nil {
		t.Fatal("mutator rejection ignored")
	}
	equal(t, n.Name.V, map[string]any{"nl": "HALLO"})
}

func TestFallbackFilteringAndMissingCallback(t *testing.T) {
	ctx := t.Context()
	for _, test := range []struct {
		name                  string
		value                 any
		allowNull, allowEmpty bool
		want                  any
	}{
		{"null filtered", nil, false, false, "Fallback"},
		{"null allowed", nil, true, false, nil},
		{"empty filtered", "", false, false, "Fallback"},
		{"empty allowed", "", false, true, ""},
		{"zero", 0, false, false, 0},
		{"false", false, false, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			n := NewsItem{Name: db.NewJSON[any](map[string]any{"nl": test.value, "en": "Fallback"})}
			view := translatable.For(&n, translatable.Config{FallbackLocale: "en", AllowNull: test.allowNull, AllowEmptyString: test.allowEmpty})
			value, err := view.GetTranslation(ctx, "name", "nl", true)
			check(t, err)
			equal(t, value, test.want)
			if test.value == nil {
				present, err := view.HasTranslation("name", "nl")
				check(t, err)
				equal(t, present, false)
			}
		})
	}
	n := NewsItem{Name: db.NewJSON[any](map[string]any{"nl": "Hallo", "fr": "Bonjour"})}
	cfg := translatable.Config{FallbackLocale: "en", FallbackAny: true}
	view := translatable.For(&n, cfg)
	value, err := view.GetTranslation(ctx, "name", "de", true)
	check(t, err)
	equal(t, value, "Bonjour")
	value, err = view.GetTranslation(ctx, "name", "de", false)
	check(t, err)
	equal(t, value, "")
	calls := 0
	cfg.MissingKey = func(_ context.Context, missing translatable.MissingTranslation) (*string, error) {
		calls++
		equal(t, missing.FallbackLocale, "fr")
		equal(t, missing.Model, &n)
		replacement := "Guten Tag"
		return &replacement, nil
	}
	view = translatable.For(&n, cfg)
	value, err = view.GetTranslation(ctx, "name", "de", true)
	check(t, err)
	equal(t, value, "Guten Tag")
	_, err = view.GetTranslation(ctx, "name", "nl", true)
	check(t, err)
	equal(t, calls, 1)
	cfg.MissingKey = func(context.Context, translatable.MissingTranslation) (*string, error) {
		return nil, errors.New("remote unavailable")
	}
	value, err = translatable.For(&n, cfg).GetTranslation(ctx, "name", "de", true)
	check(t, err)
	equal(t, value, "Bonjour")
	n.Name.V = nil
	value, err = view.GetTranslation(ctx, "name", "de", true)
	check(t, err)
	equal(t, value, nil)
}

func TestErrorsClearingAndFactoryValues(t *testing.T) {
	client := newApp(t, translatable.New())
	ctx := client.Context()
	n := NewsItem{Name: db.NewJSON[any](map[string]any{"en": "Hello"})}
	view := translatable.For(&n, translatable.DefaultConfig())
	if _, err := view.GetTranslations("secret", nil); !errors.Is(err, translatable.ErrNotTranslatable) {
		t.Fatal(err)
	}
	n.Meta.V = "malformed"
	if _, err := view.GetTranslations("meta->description", nil); !errors.Is(err, translatable.ErrInvalidTranslations) {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := view.SetTranslation(canceled, "name", "en", "lost"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	equal(t, n.Name.V, map[string]any{"en": "Hello"})
	if err := view.SetTranslation(ctx, "name", "en", make(chan int)); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	check(t, view.SetAttribute(ctx, "name", []any{}))
	equal(t, n.Name.V, map[string]any{})
	check(t, view.SetAttribute(ctx, "name", []any{"a"}))
	equal(t, n.Name.V, map[string]any{"en": []any{"a"}})
	values, err := translatable.FactoryTranslations([]string{"en", "nl"}, []any{"Hello", "Hallo"})
	check(t, err)
	equal(t, values, map[string]any{"en": "Hello", "nl": "Hallo"})
	_, err = translatable.FactoryTranslations([]string{"en"}, []any{})
	if err == nil {
		t.Fatal("factory length mismatch accepted")
	}
	values, err = translatable.FactoryTranslations([]string{"en", "nl"}, false)
	check(t, err)
	equal(t, values, map[string]any{"en": false, "nl": false})
}

func TestFactoryTranslationsPersistThroughNativeFactories(t *testing.T) {
	client := newApp(t, translatable.New(), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	news := factory.New(func(_ *factory.Faker) NewsItem {
		values, err := translatable.FactoryTranslations([]string{"en", "nl"}, "News")
		check(t, err)
		return NewsItem{Name: db.NewJSON[any](values)}
	})
	created := client.Create(news.State(func(_ *factory.Faker, n *NewsItem) {
		values, err := translatable.FactoryTranslations([]string{"en", "nl"}, []any{"Hello", "Hallo"})
		check(t, err)
		n.Name = db.NewJSON[any](values)
	}))
	loaded, err := model.Find[NewsItem](client.Context(), created.ID)
	check(t, err)
	equal(t, loaded.Name.V, map[string]any{"en": "Hello", "nl": "Hallo"})
}

func TestListenerFailuresLeaveTheModelChanged(t *testing.T) {
	want := errors.New("listener failed")
	client := newApp(t, translatable.New(), laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
		opts.Listeners = []laravel.Listener{laravel.Listen(func(context.Context, translatable.TranslationHasBeenSetEvent) error { return want })}
	}))
	n := NewsItem{}
	err := translatable.For(&n, translatable.DefaultConfig()).SetTranslation(client.Context(), "name", "en", "Hello")
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want listener error", err)
	}
	equal(t, n.Name.V, map[string]any{"en": "Hello"})
}

type StoredNewsItem struct {
	ID   int64                    `json:"id"`
	Name *db.JSON[jsontext.Value] `json:"name"`
	Meta *db.JSON[jsontext.Value] `json:"meta"`
}

func (*StoredNewsItem) TableName() string { return "stored_news_items" }
func (*StoredNewsItem) TranslatableAttributes() []string {
	return []string{"name", "meta->description"}
}
func (n *StoredNewsItem) field(column string) **db.JSON[jsontext.Value] {
	if column == "meta" {
		return &n.Meta
	}
	return &n.Name
}
func (n *StoredNewsItem) TranslationAttribute(column string) (any, error) {
	if field := *n.field(column); field != nil {
		return field.V, nil
	}
	return nil, nil
}
func (n *StoredNewsItem) SetTranslationAttribute(column string, value any) error {
	if value == nil {
		*n.field(column) = nil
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
	*n.field(column) = &db.JSON[jsontext.Value]{V: text}
	return nil
}

func storedText(column *db.JSON[jsontext.Value]) string {
	if column == nil {
		return ""
	}
	return string(column.V)
}

func TestJSONTextAttributesKeepTheStoredLocaleOrder(t *testing.T) {
	client := newApp(t, translatable.New(), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	check(t, schema.Create(ctx, "stored_news_items", func(table *schema.Blueprint) {
		table.ID()
		table.JSON("name").Nullable()
		table.JSON("meta").Nullable()
	}))
	_, err := db.Exec(ctx, "insert into stored_news_items (name, meta) values (?, ?)",
		`{"en":"Gift card","ar":"بطاقة هدية"}`,
		`{"sibling":"keep","description":{"fr":"Carte","en":"Card"}}`)
	check(t, err)
	n, err := model.Query[StoredNewsItem]().First(ctx)
	check(t, err)
	view := translatable.For(&n, translatable.Config{Locale: "en", FallbackLocale: "de", FallbackAny: true})
	value, err := view.GetTranslation(ctx, "name", "fr", true)
	check(t, err)
	equal(t, value, "Gift card")
	locales, err := view.TranslatedLocales("name")
	check(t, err)
	equal(t, locales, []string{"en", "ar"})
	locales, err = view.Locales()
	check(t, err)
	equal(t, locales, []string{"en", "ar", "fr"})
	check(t, view.SetTranslation(ctx, "name", "fr", "Carte cadeau"))
	equal(t, storedText(n.Name), `{"en":"Gift card","ar":"بطاقة هدية","fr":"Carte cadeau"}`)
	check(t, view.ForgetTranslation(ctx, "name", "en"))
	equal(t, storedText(n.Name), `{"ar":"بطاقة هدية","fr":"Carte cadeau"}`)
	check(t, view.SetTranslation(ctx, "meta->description", "ar", "بطاقة"))
	equal(t, storedText(n.Meta), `{"sibling":"keep","description":{"fr":"Carte","en":"Card","ar":"بطاقة"}}`)
	check(t, model.Save(ctx, &n))
	stored, err := db.SelectOne[string](ctx, "select name from stored_news_items where id = ?", n.ID)
	check(t, err)
	equal(t, stored, `{"ar":"بطاقة هدية","fr":"Carte cadeau"}`)
	check(t, view.ForgetTranslations(ctx, "name", true))
	equal(t, n.Name, (*db.JSON[jsontext.Value])(nil))
	check(t, view.SetTranslations(ctx, "name", map[string]any{"nl": "Kaart", "en": "Card"}))
	equal(t, storedText(n.Name), `{"en":"Card","nl":"Kaart"}`)
	n.Name.V = jsontext.Value(`{"en":`)
	if _, err := view.GetTranslations("name", nil); !errors.Is(err, translatable.ErrInvalidTranslations) {
		t.Fatal(err)
	}
}

func ExampleTranslations_GetTranslation() {
	n := NewsItem{Name: db.NewJSON[any](map[string]any{"en": "Hello", "nl": "Hallo"})}
	view := translatable.For(&n, translatable.DefaultConfig())
	value, err := view.GetTranslation(context.Background(), "name", "nl", false)
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output: Hallo
}
