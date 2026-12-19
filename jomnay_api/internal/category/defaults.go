package category

import "jomnay-api/pkg/i18n"

type defaultCategory struct {
	key   string // i18n key suffix
	icon  string
	color string
}

var defaultCategories = []defaultCategory{
	{"food", "restaurant", "#FF8A65"},
	{"transport", "directions_car", "#4FC3F7"},
	{"shopping", "shopping_bag", "#BA68C8"},
	{"bills", "receipt_long", "#FFD54F"},
	{"health", "local_hospital", "#E57373"},
	{"entertainment", "movie", "#81C784"},
	{"other", "category", "#90A4AE"},
}

func Defaults(lang string) []Category {
	out := make([]Category, 0, len(defaultCategories))
	for _, d := range defaultCategories {
		icon, color := d.icon, d.color

		out = append(out, Category{
			Name:  i18n.T(lang, "default_category_"+d.key),
			Icon:  &icon,
			Color: &color,
		})
	}
	return out
}
