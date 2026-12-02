package translatable

import "go.laravel.com/model"

// WhereLocale constrains a model query to a non-null raw locale value.
func WhereLocale[T any](column, locale string) func(*model.Builder[T]) *model.Builder[T] {
	return WhereLocales[T](column, []string{locale})
}

// WhereLocales ORs locales inside one group. Empty locales match no rows.
func WhereLocales[T any](column string, locales []string) func(*model.Builder[T]) *model.Builder[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		if len(locales) == 0 {
			return q.WhereRaw("1 = 0")
		}
		return q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			for _, locale := range locales {
				q = q.OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] { return q.WhereNotNull(column + "->" + locale) })
			}
			return q
		})
	}
}

// WhereJSONContainsLocale compares an explicit locale using a bound SQL value.
// Operators and JSON selectors follow Laravel's query builder validation.
func WhereJSONContainsLocale[T any](column, locale string, value any, operator string) func(*model.Builder[T]) *model.Builder[T] {
	return WhereJSONContainsLocales[T](column, []string{locale}, value, operator)
}

// WhereJSONContainsLocales compares any supplied locale in one OR group.
func WhereJSONContainsLocales[T any](column string, locales []string, value any, operator string) func(*model.Builder[T]) *model.Builder[T] {
	if operator == "" {
		operator = "="
	}
	return func(q *model.Builder[T]) *model.Builder[T] {
		if len(locales) == 0 {
			return q.WhereRaw("1 = 0")
		}
		return q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			for _, locale := range locales {
				q = q.OrWhere(column+"->"+locale, operator, value)
			}
			return q
		})
	}
}

// WhereTranslationLike searches translated values, not keys. Nil locales uses
// cfg.Locales, then cfg.Locale. Empty non-nil locales or columns match no rows.
// SQL LIKE wildcards in search retain their meaning. SQLite case folding is ASCII-only.
func WhereTranslationLike[T any](columns []string, search string, locales []string, cfg Config) func(*model.Builder[T]) *model.Builder[T] {
	if locales == nil {
		locales = cfg.Locales
		if len(locales) == 0 {
			locale := cfg.Locale
			if locale == "" {
				locale = "en"
			}
			locales = []string{locale}
		}
	}
	return func(q *model.Builder[T]) *model.Builder[T] {
		if len(columns) == 0 || len(locales) == 0 {
			return q.WhereRaw("1 = 0")
		}
		return q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			for _, column := range columns {
				for _, locale := range locales {
					q = q.OrWhereLike(column+"->"+locale, "%"+search+"%", false)
				}
			}
			return q
		})
	}
}
