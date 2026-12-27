package nmt

import (
	"slices"
	"testing"

	"app/models"
)

func TestParseScale(t *testing.T) {
	want := []models.NmtScalePoint{{Score: 5, Result: 100}, {Score: 6, Result: 110}, {Score: 7, Result: 110}, {Score: 8, Result: 200}}
	for _, text := range []string{
		"5 100\n6 110\n7 110\n8 200",
		"8\t200\r\n7\t110\r\n\r\n6\t110\r\n5\t100\r\n",
		"5 – 100\n6—110\n7;110\n8 = 200",
	} {
		points, err := ParseScale(text)
		if err != nil || !slices.Equal(points, want) {
			t.Errorf("ParseScale(%q) = %v, %v", text, points, err)
		}
	}
	if MaxScore(want) != 8 || MaxScore(nil) != 0 {
		t.Error("MaxScore")
	}

	for name, text := range map[string]string{
		"порожньо": "", "один рядок": "5 100", "пропуск": "5 100\n7 120", "повтор": "5 100\n5 110",
		"спадає": "5 120\n6 110", "замало": "5 99\n6 110", "забагато": "5 100\n6 201", "нуль балів": "0 100\n1 110",
		"не число": "пʼять 100\n6 110", "зайве": "5 100 7\n6 110",
	} {
		if points, err := ParseScale(text); err == nil {
			t.Errorf("%s: прийнято %v", name, points)
		}
	}
}
