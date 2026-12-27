package nmt

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// Межі тексту таблиці й галузевого коефіцієнта.
const (
	MaxCoefficientsText = 30000
	MaxSupportFactor    = 1.5
)

// specialtyColumns — код, назва, три обовʼязкові предмети, шість на вибір і творчий конкурс.
const specialtyColumns = 12

func badSpecialty(line int) error {
	return input.Invalid("rows", fmt.Sprintf("Line %d: write the code, the name and 10 coefficients separated by semicolons or tabs.", line))
}

// coefficient читає «0,35» або «0.35»; прочерк — нуль (предмета чи конкурсу немає).
func coefficient(cell string) (float64, bool) {
	if cell == "" || cell == "-" || cell == "–" || cell == "—" {
		return 0, true
	}
	value, err := strconv.ParseFloat(strings.Replace(cell, ",", ".", 1), 64)

	return value, err == nil && value > 0 && value <= 1
}

// ParseSpecialties — рядки додатка: клітинки через крапку з комою чи табуляцію. Плюс в
// останній, тринадцятій, клітинці — спеціальність з особливою підтримкою.
func ParseSpecialties(text string) ([]models.NmtSpecialty, error) {
	specialties := []models.NmtSpecialty{}
	number := 0
	for line := range strings.Lines(text) {
		number++
		// Кінцеві табуляції лишаємо: у рядку з таблиці порожня остання клітинка — теж клітинка.
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		separator := ";"
		if strings.Contains(line, "\t") {
			separator = "\t"
		}
		cells := strings.Split(line, separator)
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		supported := false
		if len(cells) == specialtyColumns+1 {
			if last := cells[specialtyColumns]; last == "+" {
				supported = true
			} else if last != "" {
				return nil, badSpecialty(number)
			}
			cells = cells[:specialtyColumns]
		}
		if len(cells) != specialtyColumns || cells[0] == "" || cells[1] == "" ||
			utf8.RuneCountInString(cells[0]) > 50 || utf8.RuneCountInString(cells[1]) > 255 {
			return nil, badSpecialty(number)
		}
		var k [specialtyColumns - 2]float64
		for i := range k {
			var ok bool
			// Без творчого конкурсу спеціальність буває, без коефіцієнта предмета — ні.
			if k[i], ok = coefficient(cells[i+2]); !ok || (k[i] == 0 && i != len(k)-1) {
				return nil, badSpecialty(number)
			}
		}
		specialties = append(specialties, models.NmtSpecialty{
			Code: cells[0], Name: cells[1], Ukrainian: k[0], Math: k[1], History: k[2],
			Electives: models.NmtElectives{Foreign: k[3], Biology: k[4], Physics: k[5], Chemistry: k[6], Literature: k[7], Geography: k[8]},
			Creative:  k[9], Supported: supported,
		})
	}
	if len(specialties) == 0 {
		return nil, input.Invalid("rows", "Add at least one specialty.")
	}

	return specialties, nil
}

// AllCoefficients — набори всіх років, новіші першими.
func AllCoefficients(ctx context.Context) ([]models.NmtCoefficients, error) {
	sets, err := model.Query[models.NmtCoefficients]().OrderByDesc("year").Get(ctx)
	if sets == nil {
		sets = []models.NmtCoefficients{}
	}

	return sets, err
}

// LatestCoefficients — набір найновішого року; nil — коефіцієнтів ще не внесли.
func LatestCoefficients(ctx context.Context) (*models.NmtCoefficients, error) {
	set, err := model.Query[models.NmtCoefficients]().OrderByDesc("year").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &set, nil
}

// HasCoefficients — чи є що рахувати: без даних посилання на калькулятор не показуємо.
func HasCoefficients(ctx context.Context) (bool, error) {
	return db.Table("nmt_coefficients").Exists(ctx)
}

// SaveCoefficients записує набір року (новий або замість наявного).
func SaveCoefficients(ctx context.Context, year int16, source string, data models.NmtCoefficientData) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `insert into nmt_coefficients (year, source, data, created_at, updated_at) values (?, ?, ?, ?, ?)
		on conflict (year) do update set source = excluded.source, data = excluded.data, updated_at = excluded.updated_at`,
		year, strings.TrimSpace(source), db.JSON[models.NmtCoefficientData]{V: data}, now, now)

	return err
}
