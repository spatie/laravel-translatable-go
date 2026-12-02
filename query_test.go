package translatable_test

import (
	"testing"

	"github.com/spatie/laravel-translatable-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestTranslationScopesUseSQLAndKeepOuterConstraints(t *testing.T) {
	client := newApp(t, translatable.New(), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	items := []NewsItem{
		{Name: db.NewJSON[any](map[string]any{"en": "A NEWS item", "nl": "Nederlands", "score": 12}), Meta: db.NewJSON[any](map[string]any{"description": map[string]any{"nl": "Een boek"}}), Published: true},
		{Name: db.NewJSON[any](map[string]any{"nl": "Nieuws", "score": 2}), Published: true},
		{Name: db.NewJSON[any](map[string]any{"en": "news hidden"}), Published: false},
		{Name: db.NewJSON[any](map[string]any{"en": nil, "de": "news key", "fr": ""}), Published: true},
	}
	for i := range items {
		check(t, model.Create(ctx, &items[i]))
	}
	for _, test := range []struct {
		name  string
		scope func(*model.Builder[NewsItem]) *model.Builder[NewsItem]
		want  []int64
	}{
		{"locale exists", translatable.WhereLocale[NewsItem]("name", "en"), []int64{items[0].ID}},
		{"locales OR", translatable.WhereLocales[NewsItem]("name", []string{"en", "nl"}), []int64{items[0].ID, items[1].ID}},
		{"raw empty counts", translatable.WhereLocale[NewsItem]("name", "fr"), []int64{items[3].ID}},
		{"exact", translatable.WhereJSONContainsLocale[NewsItem]("name", "nl", "Nieuws", ""), []int64{items[1].ID}},
		{"numeric comparison", translatable.WhereJSONContainsLocale[NewsItem]("name", "score", 9, ">"), []int64{items[0].ID}},
		{"any exact", translatable.WhereJSONContainsLocales[NewsItem]("name", []string{"en", "nl"}, "Nieuws", "="), []int64{items[1].ID}},
		{"search case insensitive", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "news", []string{"en", "nl"}, translatable.Config{}), []int64{items[0].ID}},
		{"nested search", translatable.WhereTranslationLike[NewsItem]([]string{"name", "meta->description"}, "BOEK", []string{"nl"}, translatable.Config{}), []int64{items[0].ID}},
		{"configured search", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "nieuw", nil, translatable.Config{Locales: []string{"nl"}}), []int64{items[1].ID}},
		{"current locale search", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "nieuw", nil, translatable.Config{Locale: "nl"}), []int64{items[1].ID}},
		{"wildcard", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "N%ws", []string{"en", "nl"}, translatable.Config{}), []int64{items[0].ID, items[1].ID}},
		{"empty search", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "", []string{"en", "fr"}, translatable.Config{}), []int64{items[0].ID, items[3].ID}},
		{"bound injection", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "' OR 1=1 --", []string{"en"}, translatable.Config{}), nil},
		{"no locales", translatable.WhereLocales[NewsItem]("name", nil), nil},
		{"no comparison locales", translatable.WhereJSONContainsLocales[NewsItem]("name", nil, "news", "="), nil},
		{"explicit no search locales", translatable.WhereTranslationLike[NewsItem]([]string{"name"}, "", []string{}, translatable.DefaultConfig()), nil},
		{"no columns", translatable.WhereTranslationLike[NewsItem](nil, "", nil, translatable.DefaultConfig()), nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows, err := model.Query[NewsItem]().WhereEq("published", true).Scope(test.scope).OrderBy("id").Get(ctx)
			check(t, err)
			var ids []int64
			for _, row := range rows {
				ids = append(ids, row.ID)
			}
			equal(t, ids, test.want)
		})
	}
}
