package puzzles

import (
	"strconv"
	"strings"
)

// Адреса головоломки — `/puzzles/{id}-{slug}`: id знаходить головоломку, slug із назви
// робить адресу зрозумілою людині й пошуковику. Назви українською, адреса латинкою.

var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "h", 'ґ': "g", 'д': "d", 'е': "e", 'є': "ie",
	'ж': "zh", 'з': "z", 'и': "y", 'і': "i", 'ї': "i", 'й': "i", 'к': "k", 'л': "l",
	'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch", 'ю': "iu", 'я': "ia",
	'ь': "", 'ʼ': "", '\'': "", '’': "",
}

const maxSlug = 60

// Slug — назва латинкою через дефіси; порожня, якщо в назві немає літер і цифр.
func Slug(title string) string {
	var slug strings.Builder
	dash := false
	for _, char := range strings.ToLower(title) {
		latin, known := translit[char]
		switch {
		case known:
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			latin = string(char)
		default:
			dash = slug.Len() > 0
			continue
		}
		if latin == "" {
			continue
		}
		if dash {
			slug.WriteByte('-')
			dash = false
		}
		slug.WriteString(latin)
		if slug.Len() >= maxSlug {
			break
		}
	}

	return strings.TrimRight(slug.String(), "-")
}

// Path — канонічна адреса головоломки.
func Path(id int64, title string) string {
	path := "/puzzles/" + strconv.FormatInt(id, 10)
	if slug := Slug(title); slug != "" {
		path += "-" + slug
	}

	return path
}

// IDFromRoute — id з параметра адреси: `15` або `15-nazva`. ok=false — це не адреса
// головоломки.
func IDFromRoute(param string) (int64, bool) {
	digits, _, _ := strings.Cut(param, "-")
	id, err := strconv.ParseInt(digits, 10, 64)

	return id, err == nil && id > 0
}
