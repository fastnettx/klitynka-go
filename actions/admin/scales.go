package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ScaleRow — рядок списку шкал оцінок.
type ScaleRow struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Course    *string   `json:"course"`
	Owner     *string   `json:"owner"`
	Summary   string    `json:"summary"`
	UpdatedAt time.Time `json:"updated_at"`
	CanEdit   bool      `json:"can_edit"`
}

// Тип шкали: системна (без власника) чи шкала курсу.
const (
	ScaleSystem = "system"
	ScaleCourse = "course"
)

// SystemScaleID — id системної шкали: без власника, найменший id.
func SystemScaleID(ctx context.Context) (int64, error) {
	return db.Table("grading_scales").WhereNull("owner_id").OrderBy("id").Value[int64](ctx, "id")
}

// Scales — GradingScaleResource::table: спершу шкали без власника, далі за id; без
// сторінок. kind: ScaleSystem — без власника, ScaleCourse — з власником, "" — усі.
func Scales(ctx context.Context, search, kind string, canEdit func(isSystem bool) bool) ([]ScaleRow, error) {
	systemID, err := SystemScaleID(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	query := model.Query[models.GradingScale]()
	if search != "" {
		query = query.WhereRaw("name ilike ? escape '!'", likePattern(search))
	}
	switch kind {
	case ScaleSystem:
		query = query.WhereNull("owner_id")
	case ScaleCourse:
		query = query.WhereNotNull("owner_id")
	}
	scales, err := query.OrderByRaw("owner_id is not null").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(scales))
	ownerIDs := []int64{}
	for i, scale := range scales {
		ids[i] = scale.ID
		if scale.OwnerID != nil {
			ownerIDs = append(ownerIDs, *scale.OwnerID)
		}
	}
	titles, err := courseTitlesOfScales(ctx, ids)
	if err != nil {
		return nil, err
	}
	owners, err := namesOf(ctx, ownerIDs)
	if err != nil {
		return nil, err
	}

	rows := make([]ScaleRow, len(scales))
	for i, scale := range scales {
		isSystem := scale.ID == systemID
		row := ScaleRow{
			ID:        scale.ID,
			Name:      scale.Name,
			Kind:      ScaleCourse,
			Summary:   ScaleSummary(scale.Thresholds.V),
			UpdatedAt: scale.UpdatedAt,
			CanEdit:   canEdit(isSystem),
		}
		if scale.OwnerID == nil {
			row.Kind = ScaleSystem
		} else if name, ok := owners[*scale.OwnerID]; ok {
			row.Owner = &name
		}
		if list := titles[scale.ID]; len(list) > 0 {
			joined := strings.Join(list, ", ")
			row.Course = &joined
		}
		rows[i] = row
	}

	return rows, nil
}

func courseTitlesOfScales(ctx context.Context, scaleIDs []int64) (map[int64][]string, error) {
	out := map[int64][]string{}
	if len(scaleIDs) == 0 {
		return out, nil
	}

	type row struct {
		GradingScaleID int64
		Title          string
	}
	rows, err := db.Select[row](ctx,
		`select grading_scale_id, title from courses where grading_scale_id in (?) order by id`, db.In(scaleIDs))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.GradingScaleID] = append(out[r.GradingScaleID], r.Title)
	}

	return out, nil
}

func namesOf(ctx context.Context, userIDs []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(userIDs) == 0 {
		return out, nil
	}

	users, err := model.Query[models.User]().WhereIn("id", userIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		out[user.ID] = user.Name
	}

	return out, nil
}

// ScaleSummary — «12 — від 96%, 11 — від 90%, …» від вищої оцінки до нижчої.
func ScaleSummary(thresholds []models.GradeThreshold) string {
	sorted := SortedThresholds(thresholds)
	parts := make([]string, len(sorted))
	for i, t := range sorted {
		parts[i] = fmt.Sprintf("%d — від %d%%", t.Grade, t.Min)
	}

	return strings.Join(parts, ", ")
}

// SortedThresholds — від вищої оцінки до нижчої.
func SortedThresholds(thresholds []models.GradeThreshold) []models.GradeThreshold {
	sorted := slices.Clone(thresholds)
	if sorted == nil {
		sorted = []models.GradeThreshold{}
	}
	slices.SortStableFunc(sorted, func(a, b models.GradeThreshold) int { return b.Grade - a.Grade })

	return sorted
}
