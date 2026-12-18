// Порт рядок у рядок PHP-класу App\Support\ParsedNumber (Laravel-версія
// «Клітинки»). Поведінка — та сама, включно з байтовими лімітами й ASCII-цифрами.
package numbers

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Parsed — число так, як його пишуть у школі: `-2`, `0,75`, `0.75`, `3/4`,
// `- 3 / 4`, мішане `1 1/2` (= 1,5) і розряди через пробіл `12 500`.
// Типографський мінус (−) допускається. Інші пробіли між цифрами — помилка:
// `2 5` не стає 25, а `1 1/2` не стає 11/2.
type Parsed struct {
	// Normalized — запис, який зберігається в answer_spec.value.
	Normalized string
	// Value — значення числа.
	Value float64
}

// MaxLength — довше число в шкільній задачі не трапляється, а точність float
// усе одно скінченна. Байти після нормалізації (PHP strlen).
const MaxLength = 30

var (
	// PHP: '/ ?([\/-]) ?/' — без /u, байтовий.
	signSpaces = regexp.MustCompile(` ?([/-]) ?`)
	// PHP: '/^-?\d{1,3}( \d{3})+([.,]\d+)?$/' — \d без /u лише ASCII.
	thousands = regexp.MustCompile(`^-?[0-9]{1,3}( [0-9]{3})+([.,][0-9]+)?$`)
	// PHP: '/^(-?)(?:(\d+) )?(\d+)\/(\d+)$/'.
	fraction = regexp.MustCompile(`^(-?)(?:([0-9]+) )?([0-9]+)/([0-9]+)$`)
	// PHP: '/^-?\d+([.,]\d+)?$/'.
	decimal = regexp.MustCompile(`^-?[0-9]+([.,][0-9]+)?$`)
)

// Parse — PHP ParsedNumber::parse; false там, де PHP повертає null.
func Parse(input string) (Parsed, bool) {
	text := strings.NewReplacer("−", "-", "–", "-", " ", " ").Replace(input)
	// preg_replace('/\s+/u', …) на невалідному UTF-8 повертає null → `?? ''`.
	if !utf8.ValidString(text) {
		text = ""
	}
	text = phpTrim(collapseSpaces(text))

	if len(text) > MaxLength {
		return Parsed{}, false
	}

	// Пробіли навколо знака й риски дробу нічого не значать: `- 3 / 4`.
	text = signSpaces.ReplaceAllString(text, "${1}")

	// Розряди: `12 500` чи `1 000,5` — групи рівно по три цифри.
	if thousands.MatchString(text) {
		text = strings.ReplaceAll(text, " ", "")
	}

	if f := fraction.FindStringSubmatch(text); f != nil {
		if phpInt(f[4]) == 0 {
			return Parsed{}, false
		}

		// Мішане число — лише правильний дріб після цілої частини. `1 000/4`
		// (розряди в чисельнику) не стає «1 і 0/4»: таке краще не розпізнати.
		if f[2] != "" && (strings.HasPrefix(f[3], "0") || phpInt(f[3]) >= phpInt(f[4])) {
			return Parsed{}, false
		}

		sign := int64(1)
		if f[1] == "-" {
			sign = -1
		}
		whole := int64(0)
		if f[2] != "" {
			whole = phpInt(f[2])
		}

		return Parsed{Normalized: text, Value: mixedValue(sign, whole, phpInt(f[3]), phpInt(f[4]))}, true
	}

	if decimal.MatchString(text) {
		v, _ := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)

		return Parsed{Normalized: text, Value: v}, true
	}

	return Parsed{}, false
}

// mixedValue — `$sign * ($whole + (int) $num / (int) $den)` з PHP-типами:
// int/int ділиться націло в int, інакше — float; переповнення int стає float.
func mixedValue(sign, whole, num, den int64) float64 {
	if num%den == 0 {
		q := num / den
		if sum, ok := addInt(whole, q); ok {
			return float64(sign * sum)
		}

		return float64(sign) * (float64(whole) + float64(q))
	}

	return float64(sign) * (float64(whole) + float64(num)/float64(den))
}

func addInt(a, b int64) (int64, bool) {
	sum := a + b
	if (b > 0 && sum < a) || (b < 0 && sum > a) {
		return 0, false
	}

	return sum, true
}

// phpInt — PHP `(int) "digits"`: рядок лише з ASCII-цифр, переповнення
// насичується до PHP_INT_MAX.
func phpInt(digits string) int64 {
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return math.MaxInt64
	}

	return v
}

// collapseSpaces — preg_replace('/\s+/u', ' ', …): з /u PCRE вмикає UCP, і \s
// ловить увесь Unicode-пробіл. U+180E (монгольський розділювач голосних) PCRE теж
// вважає пробілом, а unicode.IsSpace — ні (звірено з PHP 8.4).
func collapseSpaces(s string) string {
	var b strings.Builder
	inSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) || r == '\u180E' {
			if !inSpace {
				b.WriteByte(' ')
			}
			inSpace = true

			continue
		}
		inSpace = false
		b.WriteRune(r)
	}

	return b.String()
}

// phpTrim — PHP trim() зі стандартним набором символів.
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0B")
}
