package answercheck

import (
	"bytes"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Значення відповіді — сирий JSON, як його прислав учень і як він лежить у
// answers.value: лише так видно різницю між `1` і `1.0` чи `"1"`, яку PHP
// (`is_int`, `===`) розрізняє.

// decode — json_decode($raw, true): числа лишаються json.Number, щоб не
// загубити, ціле це чи дробове. nil або `null` — nil.
func decode(raw json.RawMessage) (any, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, true
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}

	return value, true
}

func encode(value any) json.RawMessage {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)

	return bytes.TrimRight(buf.Bytes(), "\n")
}

// isEmptyArray — PHP `[]`: і порожній список, і порожній обʼєкт (json_decode
// з assoc дає з `{}` теж порожній масив).
func isEmptyArray(value any) bool {
	switch v := value.(type) {
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	}

	return false
}

var integerSyntax = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)

// phpInt — чи це PHP int після json_decode: ціле без крапки й експоненти, що
// влазить у int64 (більше PHP перетворює на float).
func phpInt(value any) (int64, bool) {
	number, ok := value.(json.Number)
	if !ok || !integerSyntax.MatchString(string(number)) {
		return 0, false
	}
	n, err := strconv.ParseInt(string(number), 10, 64)

	return n, err == nil
}

// phpString — PHP `(string) $value` для скаляра з json_decode.
func phpString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return ""
	case json.Number:
		if n, ok := phpInt(v); ok {
			return strconv.FormatInt(n, 10)
		}
		f, _ := v.Float64()
		return phpFloatString(f)
	default:
		return "Array"
	}
}

// phpFloatString — `(string) $float` у PHP 8: 14 значущих цифр (ini precision),
// експонента з `E`, коли десяткова кома далеко: `0.75`, `1`, `1.0E+15`, `1.0E-5`.
func phpFloatString(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case math.IsNaN(f):
		return "NAN"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}

	scientific := strconv.FormatFloat(f, 'e', 13, 64)
	mantissa, exponent, _ := strings.Cut(scientific, "e")
	exp, _ := strconv.Atoi(exponent)
	sign := ""
	if strings.HasPrefix(mantissa, "-") {
		sign, mantissa = "-", mantissa[1:]
	}
	digits := strings.TrimRight(strings.Replace(mantissa, ".", "", 1), "0")
	decpt := exp + 1

	if decpt < -3 || decpt > 14 {
		fraction := digits[1:]
		if fraction == "" {
			fraction = "0"
		}
		expSign := "+"
		if exp < 0 {
			expSign, exp = "-", -exp
		}
		return sign + digits[:1] + "." + fraction + "E" + expSign + strconv.Itoa(exp)
	}

	// Число вже округлене до 14 цифр; 'f' з -1 пише найкоротший запис без експоненти.
	rounded, _ := strconv.ParseFloat(scientific, 64)

	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

// phpFloat — PHP `(float) $value` для значення зі специфікації.
func phpFloat(value any) float64 {
	switch v := value.(type) {
	case json.Number:
		f, _ := v.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(leadingNumber.FindString(strings.TrimLeft(v, " \t\n\r\v\f")), 64)
		return f
	case bool:
		if v {
			return 1
		}
	}

	return 0
}

var leadingNumber = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?`)

// phpIntval — PHP intval() для елемента списку відповідей.
func phpIntval(value any) int64 {
	switch v := value.(type) {
	case json.Number:
		if n, ok := phpInt(v); ok {
			return n
		}
		f, _ := v.Float64()
		return int64(f)
	case string:
		return int64(phpFloat(v))
	case bool:
		if v {
			return 1
		}
	case []any:
		if len(v) > 0 {
			return 1
		}
	case map[string]any:
		if len(v) > 0 {
			return 1
		}
	}

	return 0
}
