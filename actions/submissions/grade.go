package submissions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// Grade — GradeSubmissionService. Бали → відсоток → оцінка 1–12 за шкалою курсу
// (TUTORING_PLAN.md, розділ 3). Бал задачі — `teacher_points ?? auto_points ?? 0`,
// не більше балів задачі; максимум — сума балів задач у завданні. Викликати
// всередині транзакції, з заблокованою здачею (lock).
//
// status — `returned`, коли викладач повертає роботу (G6): бали й оцінка лишаються
// в цій спробі як історія. graderID — nil для автоперевірки.
func Grade(ctx context.Context, submission *models.Submission, graderID *int64, status models.SubmissionStatus) error {
	items, err := model.Query[models.AssignmentProblem]().
		WhereEq("assignment_id", submission.AssignmentID).
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return err
	}
	answers, err := answersByProblem(ctx, submission.ID)
	if err != nil {
		return err
	}

	// Відкритий курс, ручну перевірку не прийнято (ліміт або дедлайн): такі задачі не
	// входять ні в бали, ні в максимум — оцінка лише за те, що перевірено.
	skipManual := submission.ManualReviewSkipped()

	maxScore, score := numeric.FromInt(0), numeric.FromInt(0)
	for _, item := range items {
		if answer := answers[item.ProblemID]; skipManual && answer != nil && awaitsTeacher(answer) {
			continue
		}
		points := numeric.FromInt(int64(item.Points))
		maxScore = maxScore.Add(points)
		score = score.Add(minDecimal(points, answerPoints(answers[item.ProblemID])))
	}

	// round($score / $maxScore * 100, 2): ділимо десятковими, без похибки float.
	percent := numeric.FromInt(0).Round(2)
	if maxScore.Sign() > 0 {
		percent = score.Mul(numeric.FromInt(100)).Div(maxScore, 2)
	}

	// Повернути можна й без балів за розгорнуті задачі. Тоді відсоток і оцінка
	// були б вигадані (неоцінене — нуль), тож у спробі лишаються лише набрані бали.
	isPartial := false
	if status == models.SubmissionReturned {
		for _, answer := range answers {
			if awaitsTeacher(answer) {
				isPartial = true
			}
		}
	}

	var grade *int16
	var storedPercent any
	if !isPartial {
		scale, err := scaleUnderLock(ctx, submission.Assignment.CourseID)
		if err != nil {
			return err
		}
		g := int16(scale.GradeFor(percent.Float64()))
		grade, storedPercent = &g, percent
	}

	values := db.Values{
		"status":    status,
		"score":     score,
		"max_score": maxScore,
		"percent":   storedPercent,
		"grade_12":  grade,
		"graded_at": date.Now(ctx),
		"graded_by": graderID,
	}
	// Відкритий курс (G17): роботу, яку взяв із черги один, оцінив інший (викладач
	// курсу) — закріплення знімаємо, щоб перший не лишився з доступом до неї.
	if submission.ClaimedBy != nil && (graderID == nil || *graderID != *submission.ClaimedBy) {
		values["claimed_by"], values["claimed_at"] = nil, nil
	}

	return model.Update(ctx, submission, values)
}

// scaleUnderLock читає шкалу під спільним блокуванням курсу: зміна шкали (G6)
// тримає курс ексклюзивно до коміту. Без цього оцінка за старою шкалою могла б
// записатися вже після перерахунку й лишитися такою.
//
// Викликач уже тримає цей замок, узятий ДО замків завдання й здачі
// (lockCourseShared): порядок «курс → завдання → здача» той самий, що у видачі,
// зміні завдання й вступі. Узятий тут уперше, після здачі, він давав взаємне
// блокування зі зміною виданого завдання (перевірено двома сесіями Postgres).
func scaleUnderLock(ctx context.Context, courseID int64) (models.GradingScale, error) {
	course, err := model.Query[models.Course]().WhereEq("id", courseID).SharedLock().First(ctx)
	if err != nil {
		return models.GradingScale{}, err
	}

	return ResolveScale(ctx, &course)
}

// ResolveScale — ResolveGradingScaleService: шкала курсу, а якщо викладач свою не
// задав — системна (без власника, найменший id).
func ResolveScale(ctx context.Context, course *models.Course) (models.GradingScale, error) {
	if course.GradingScaleID != nil {
		scale, err := model.Find[models.GradingScale](ctx, *course.GradingScaleID)
		if err == nil {
			return scale, nil
		}
		if !db.IsNotFound(err) {
			return models.GradingScale{}, err
		}
	}

	return model.Query[models.GradingScale]().WhereNull("owner_id").OrderBy("id").First(ctx)
}

func answersByProblem(ctx context.Context, submissionID int64) (map[int64]*models.Answer, error) {
	answers, err := model.Query[models.Answer]().WhereEq("submission_id", submissionID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	byProblem := make(map[int64]*models.Answer, len(answers))
	for i := range answers {
		byProblem[answers[i].ProblemID] = &answers[i]
	}

	return byProblem, nil
}

// answerPoints — Answer::points(): `teacher_points ?? auto_points ?? 0`; немає
// відповіді — 0.
func answerPoints(answer *models.Answer) numeric.Decimal {
	switch {
	case answer == nil:
		return numeric.FromInt(0)
	case answer.TeacherPoints != nil:
		return *answer.TeacherPoints
	case answer.AutoPoints != nil:
		return *answer.AutoPoints
	}

	return numeric.FromInt(0)
}

// awaitsTeacher — розгорнута відповідь, якій викладач ще не поставив балів.
func awaitsTeacher(answer *models.Answer) bool {
	return answer.AutoResult != nil && *answer.AutoResult == models.AnswerNeedsReview && answer.TeacherPoints == nil
}

func minDecimal(a, b numeric.Decimal) numeric.Decimal {
	if b.Cmp(a) < 0 {
		return b
	}

	return a
}
