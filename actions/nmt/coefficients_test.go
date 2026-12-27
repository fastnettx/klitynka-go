package nmt

import (
	"os"
	"strings"
	"testing"

	"app/models"
)

const mathLine = "E7; Математика; 0,3; 0,5; 0,2; 0,3; 0,2; 0,4; 0,3; 0,2; 0,2; -; +"

func TestParseSpecialties(t *testing.T) {
	want := models.NmtSpecialty{
		Code: "E7", Name: "Математика", Ukrainian: 0.3, Math: 0.5, History: 0.2,
		Electives: models.NmtElectives{Foreign: 0.3, Biology: 0.2, Physics: 0.4, Chemistry: 0.3, Literature: 0.2, Geography: 0.2},
		Supported: true,
	}
	for _, text := range []string{mathLine, "\n" + strings.ReplaceAll(mathLine, "; ", "\t") + "\r\n", strings.ReplaceAll(mathLine, ",", ".")} {
		got, err := ParseSpecialties(text)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("ParseSpecialties(%q) = %+v, %v", text, got, err)
		}
	}

	// Рядок із таблиці: творчого конкурсу немає, клітинка порожня; у назві є крапка з комою.
	want.Supported, want.Name = false, "Математика; статистика"
	cells := strings.Split(mathLine, "; ")
	cells[1] = want.Name
	tabbed := strings.Join(cells[:11], "\t") + "\t"
	for _, text := range []string{tabbed, tabbed + "\t\r\n"} {
		got, err := ParseSpecialties(text)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("ParseSpecialties(%q) = %+v, %v", text, got, err)
		}
	}

	for name, text := range map[string]string{
		"порожньо": " \n", "мало клітинок": "E7; Математика; 0,3", "зайве": mathLine + "; 1", "не плюс": strings.Replace(mathLine, "+", "так", 1),
		"без назви": strings.Replace(mathLine, "Математика", "", 1), "нуль": strings.Replace(mathLine, "0,5", "0", 1),
		"прочерк замість предмета": strings.Replace(mathLine, "0,5", "-", 1), "більше одиниці": strings.Replace(mathLine, "0,5", "5", 1),
		"не число": strings.Replace(mathLine, "0,5", "NaN", 1), "відʼємний": strings.Replace(mathLine, "0,5", "-0,5", 1),
	} {
		if got, err := ParseSpecialties(text); err == nil {
			t.Errorf("%s: прийнято %+v", name, got)
		}
	}
}

// Файли з офіційними даними 2026 року мають вставлятися у форми адмінки як є.
func TestOfficialFilesOf2026(t *testing.T) {
	read := func(name string) string {
		body, err := os.ReadFile("../../database/seeders/nmt/" + name)
		if err != nil {
			t.Fatal(err)
		}

		return string(body)
	}
	text := read("coefficients-2026.txt")
	specialties, err := ParseSpecialties(text)
	if err != nil || len(specialties) != 121 || len(text) > MaxCoefficientsText {
		t.Errorf("specialties = %d, %v; %d байтів", len(specialties), err, len(text))
	}
	points, err := ParseScale(read("scale-2026.txt"))
	if err != nil || len(points) != 28 || MaxScore(points) != 32 {
		t.Errorf("scale = %v, %v", points, err)
	}
}
