package gradebook

import (
	"regexp"
	"strconv"
	"strings"

	"app/models"
)

// bom — UTF-8 BOM: без нього Excel відкриває кирилицю кракозябрами.
const bom = "\uFEFF"

// formulaStart — імʼя чи назва, що починається з `=`, `+`, `-` чи `@`, у таблиці стала б
// формулою. Апостроф попереду лишає її текстом.
var formulaStart = regexp.MustCompile(`^[=+\-@\t\r]`)

// CSV — ExportGradebookService: журнал у CSV (рішення замовника, розділ 9). На кожне
// завдання колонки «оцінка» й «бали», пропущене — словом, остання колонка — середня
// оцінка. Розділювач `;` і UTF-8 з BOM — так Excel з українськими налаштуваннями
// відкриває файл одразу в колонки й з кирилицею. Байт у байт як fputcsv PHP-версії.
func (b *Book) CSV() string {
	header := []string{"Учень", "Група"}
	for _, assignment := range b.Assignments {
		header = append(header, assignment.Title+" — оцінка", assignment.Title+" — бали")
	}
	header = append(header, "Середня оцінка")

	var out strings.Builder
	out.WriteString(bom)
	writeCSVLine(&out, header)

	for _, row := range b.Rows {
		group := "Індивідуально"
		if row.Enrollment.StudyGroup != nil {
			group = row.Enrollment.StudyGroup.Name
		}
		line := []string{row.Enrollment.User.Name, group}
		for _, assignment := range b.Assignments {
			line = append(line, exportCells(row.Entries[assignment.ID])...)
		}
		average := ""
		if row.Average != nil {
			average = strconv.Itoa(row.Average.Grade)
		}
		writeCSVLine(&out, append(line, average))
	}

	return out.String()
}

// exportCells — оцінка й бали. Бали пишуться як «14 з 18», а не «14/18»: Excel
// перетворив би дріб на дату.
func exportCells(entry *Entry) []string {
	switch {
	case entry == nil:
		return []string{"", ""}
	case entry.isMissing():
		return []string{"пропущено", ""}
	case entry.Graded == nil || entry.Graded.Score == nil:
		return []string{"", ""}
	}

	grade := ""
	if entry.Graded.Grade12 != nil {
		grade = strconv.Itoa(int(*entry.Graded.Grade12))
	}

	return []string{grade, exportNumber(toFloat(entry.Graded.Score)) + " з " + exportNumber(toFloat(entry.Graded.MaxScore))}
}

// exportNumber — `9,5`, `10`: два знаки, без нулів у кінці, кома замість крапки.
func exportNumber(value *float64) string {
	f := 0.0
	if value != nil {
		f = *value
	}
	text := strings.TrimRight(strings.TrimRight(strconv.FormatFloat(f, 'f', 2, 64), "0"), ".")

	return strings.ReplaceAll(text, ".", ",")
}

// writeCSVLine — fputcsv з розділювачем ';', лапками '"' і без escape: поле береться в лапки, якщо
// має `;`, `"`, пробіл, табуляцію чи кінець рядка; лапки всередині подвоюються. Рядок
// закінчується "\n". encoding/csv лапкує інакше (пробіл — лише на початку), тож свій.
func writeCSVLine(out *strings.Builder, fields []string) {
	for i, field := range fields {
		if i > 0 {
			out.WriteByte(';')
		}
		if formulaStart.MatchString(field) {
			field = "'" + field
		}
		if strings.ContainsAny(field, "; \"\t\r\n") {
			out.WriteByte('"')
			out.WriteString(strings.ReplaceAll(field, `"`, `""`))
			out.WriteByte('"')
		} else {
			out.WriteString(field)
		}
	}
	out.WriteByte('\n')
}

// ExportName — zhurnal-kurs-{id}-{Y-m-d}.csv, як у PHP.
func ExportName(course *models.Course, today string) string {
	return "zhurnal-kurs-" + strconv.FormatInt(course.ID, 10) + "-" + today + ".csv"
}
