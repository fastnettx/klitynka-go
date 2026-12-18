// Тести порту PHP App\Support\ParsedNumber: нормалізований запис (таблиця з
// tests/Feature/ProblemApiTest.php через ValidateAnswerSpecService) і значення.
package numbers_test

import (
	"testing"

	"app/numbers"
)

func TestParseNormalized(t *testing.T) {
	cases := []struct {
		input      string
		normalized string
		value      float64
	}{
		{"-2", "-2", -2},
		{"0,75", "0,75", 0.75},
		{"0.75", "0.75", 0.75},
		{"3/4", "3/4", 0.75},
		{" − 3 / 4 ", "-3/4", -0.75},
		{"0.0000001", "0.0000001", 0.0000001},
		{"1 1/2", "1 1/2", 1.5},
		{"− 2 3/4", "-2 3/4", -2.75},
		{"12 500", "12500", 12500},
		{"1 000,5", "1000,5", 1000.5},
		{"7 / 8", "7/8", 0.875},
	}

	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got, ok := numbers.Parse(c.input)
			if !ok {
				t.Fatalf("Parse(%q) not ok", c.input)
			}
			if got.Normalized != c.normalized || got.Value != c.value {
				t.Errorf("Parse(%q) = {%q, %v}, want {%q, %v}", c.input, got.Normalized, got.Value, c.normalized, c.value)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	for _, input := range []string{
		"два", "1/0", "", "пʼять", "x=3", "2 5", "1 000/4", "1 3/2", "1 01/2",
		"٣", "1/2/3", "1e5", "+5",
		"1234567890123456789012345678901", // 31 байт після нормалізації
	} {
		t.Run(input, func(t *testing.T) {
			if got, ok := numbers.Parse(input); ok {
				t.Errorf("Parse(%q) = %+v, want not ok", input, got)
			}
		})
	}
}

func TestParseLengthIsBytes(t *testing.T) {
	if _, ok := numbers.Parse("123456789012345678901234567890"); !ok {
		t.Error("30 bytes must parse")
	}
}
