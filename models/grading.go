package models

import "math"

// GradeFor — GradingScale::gradeFor. Відсоток спершу округлюємо до цілого
// (77,78 → 78): учень бачить саме ціле число, і оцінка мусить відповідати тому,
// що він бачить. Далі — найвища оцінка, чий `min` не більший; без жодної — 1.
func (s GradingScale) GradeFor(percent float64) int {
	// PHP_ROUND_HALF_UP для невідʼємного відсотка — те саме, що math.Round.
	rounded := int(math.Round(percent))
	grade := 1
	for _, threshold := range s.Thresholds.V {
		if rounded >= threshold.Min && threshold.Grade > grade {
			grade = threshold.Grade
		}
	}

	return grade
}
