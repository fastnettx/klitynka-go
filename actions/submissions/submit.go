package submissions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/freelearning"
	"app/answercheck"
	"app/input"
	"app/models"
)

// Submit — SubmitSubmissionService: здати роботу. Кожна задача проходить
// автоперевірку; якщо жодна не чекає викладача, здача одразу оцінюється, інакше —
// «здано» без оцінки. Після дедлайну здати можна лише з дозволом на пізню здачу —
// тоді `is_late`. Повернену на доопрацювання — доки завдання відкрите, без позначки.
//
// Ліміт спроб тут не перевіряється (як і в PHP): він діє лише на повернення
// роботи викладачем (G6). Відповідь зʼявляється для кожної задачі — і для
// непочатих (0 балів).
func Submit(ctx context.Context, submissionID int64) (models.Submission, error) {
	var submission models.Submission
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Курс — першим: оцінка читає шкалу курсу під спільним замком, а видача,
		// зміна завдання й вступ беруть курс раніше за завдання. Візьми здача курс
		// після здачі — вийшов би цикл «курс → завдання» проти «здача → курс».
		if err := lockCourseShared(ctx, submissionID); err != nil {
			return err
		}
		var err error
		if submission, err = lock(ctx, submissionID); err != nil {
			return err
		}
		if err := assertOpen(ctx, &submission); err != nil {
			return err
		}

		items, err := model.Query[models.AssignmentProblem]().
			With("problem").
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
		withPhotos, err := answersWithPhotos(ctx, answers)
		if err != nil {
			return err
		}

		needsReview, manual := false, 0
		for _, item := range items {
			answer := answers[item.ProblemID]
			hasPhotos := answer != nil && withPhotos[answer.ID]
			result := models.AnswerResult(answercheck.Check(item.Problem.AnswerType, item.Problem.AnswerSpec.V, storedValue(answer), hasPhotos))

			var points *numeric.Decimal
			switch result {
			case models.AnswerCorrect:
				p := numeric.FromInt(int64(item.Points))
				points = &p
			case models.AnswerIncorrect:
				p := numeric.FromInt(0)
				points = &p
			}

			if answer == nil {
				created := models.Answer{SubmissionID: submission.ID, ProblemID: item.ProblemID, AutoResult: &result, AutoPoints: points}
				if err := model.Create(ctx, &created); err != nil {
					return err
				}
			} else if err := model.Update(ctx, answer, db.Values{"auto_result": result, "auto_points": points}); err != nil {
				return err
			}

			if result == models.AnswerNeedsReview {
				needsReview = true
				manual++
			}
		}

		// Повернена робота здається без огляду на дедлайн (розділ 8).
		isLate := !isRework(&submission) && StateOf(&submission, date.Now(ctx)).DeadlinePassed()
		freeReview, err := freeReviewOf(ctx, &submission, needsReview, isLate, len(items)-manual)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &submission, db.Values{
			"status":       models.SubmissionSubmitted,
			"submitted_at": date.Now(ctx),
			"is_late":      isLate,
			"free_review":  freeReview,
		}); err != nil {
			return err
		}
		submission.FreeReview = freeReview

		// Ручні задачі ніхто не перевірятиме — оцінка одразу, лише за автоперевірку.
		if !needsReview || submission.ManualReviewSkipped() {
			return Grade(ctx, &submission, nil, models.SubmissionGraded)
		}

		return nil
	})

	return submission, err
}

// answersWithPhotos — id відповідей, до яких є хоч одне фото.
func answersWithPhotos(ctx context.Context, answers map[int64]*models.Answer) (map[int64]bool, error) {
	ids := make([]int64, 0, len(answers))
	for _, answer := range answers {
		ids = append(ids, answer.ID)
	}
	found := map[int64]bool{}
	if len(ids) == 0 {
		return found, nil
	}

	owners, err := db.Table("attachments").
		WhereEq("attachable_type", model.MorphName[models.Answer]()).
		WhereIn("attachable_id", ids).
		WhereEq("collection", models.CollectionPhotos).
		Distinct().
		Pluck[int64](ctx, "attachable_id")
	if err != nil {
		return nil, err
	}
	for _, id := range owners {
		found[id] = true
	}

	return found, nil
}

// Messages of the free-learning limit — англійською, перекладає фронтенд.
const (
	freeLimitReached = "The monthly limit of teacher-checked works is used up. This work has only such problems — hand it in next month."
	freeTooLate      = "The deadline has passed. In a free course late work is not checked by a teacher."
)

// freeReviewOf — доля ручних задач у здачі відкритого курсу (G17): nil — звичайний
// курс, без ручних задач або повторна спроба (за неї ліміт уже сплачено першою);
// інакше одне з models.FreeReview*. Графік — умова безкоштовного навчання, тож після
// дедлайну людина роботу не перевіряє. Якщо перевіряти нема кому, а задач з
// автоперевіркою в роботі немає (auto == 0), здавати нічого — відмова.
func freeReviewOf(ctx context.Context, submission *models.Submission, needsReview, isLate bool, auto int) (*string, error) {
	if !submission.Assignment.Course.IsOpen || !needsReview {
		return nil, nil
	}
	if isRework(submission) {
		// Доопрацювання роботи, яку вже прийняли на перевірку, ліміт удруге не
		// витрачає. Якщо ж попередні спроби людина не перевіряла (ліміт чи дедлайн),
		// ця йде загальним шляхом — інакше повернення обходило б ліміт.
		counted := models.FreeReviewCounted
		paid, err := db.Table("submissions").
			WhereEq("assignment_id", submission.AssignmentID).
			WhereEq("student_id", submission.StudentID).
			WhereEq("free_review", counted).
			Exists(ctx)
		if err != nil {
			return nil, err
		}
		if paid {
			return &counted, nil
		}
	}

	verdict := models.FreeReviewSkippedLate
	if !isLate {
		var err error
		if verdict, err = freelearning.Reserve(ctx, submission.StudentID); err != nil {
			return nil, err
		}
	}
	if verdict != models.FreeReviewCounted && auto == 0 {
		if verdict == models.FreeReviewSkippedLate {
			return nil, input.Invalid("submission", freeTooLate)
		}

		return nil, input.Invalid("submission", freeLimitReached)
	}

	return &verdict, nil
}
