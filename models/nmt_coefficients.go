package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// NmtSpecialty — рядок додатка «Перелік предметних коефіцієнтів». Electives — четвертий
// предмет на вибір; Creative — 0, якщо творчого конкурсу немає; Supported — спеціальність
// із переліку тих, яким надається особлива підтримка.
type NmtSpecialty struct {
	Code      string       `json:"code"`
	Name      string       `json:"name"`
	Ukrainian float64      `json:"ukrainian"`
	Math      float64      `json:"math"`
	History   float64      `json:"history"`
	Electives NmtElectives `json:"electives"`
	Creative  float64      `json:"creative"`
	Supported bool         `json:"supported"`
}

// NmtElectives — коефіцієнти предметів на вибір.
type NmtElectives struct {
	Foreign    float64 `json:"foreign"`
	Biology    float64 `json:"biology"`
	Physics    float64 `json:"physics"`
	Chemistry  float64 `json:"chemistry"`
	Literature float64 `json:"literature"`
	Geography  float64 `json:"geography"`
}

// NmtCoefficientData — SupportFactor — галузевий коефіцієнт (ГК) спеціальностей з
// особливою підтримкою.
type NmtCoefficientData struct {
	SupportFactor float64        `json:"support_factor"`
	Specialties   []NmtSpecialty `json:"specialties"`
}

// NmtCoefficients — коефіцієнти року для калькулятора конкурсного бала. Дані вносить
// адміністратор з офіційного додатка; у коді їх немає.
type NmtCoefficients struct {
	model.Model

	ID        int64                       `json:"id"`
	Year      int16                       `json:"year"`
	Source    string                      `json:"source"`
	Data      db.JSON[NmtCoefficientData] `json:"data"`
	CreatedAt time.Time                   `json:"created_at"`
	UpdatedAt time.Time                   `json:"updated_at"`
}

// TableName — слово вже у множині.
func (NmtCoefficients) TableName() string { return "nmt_coefficients" }
