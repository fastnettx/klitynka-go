package submissions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/input"
	"app/models"
)

// lock — LockSubmissionService. Збереження відповіді, фото й здача однієї здачі
// йдуть по черзі: інакше автозбереження, що запізнилося, могло б змінити вже
// здану роботу, а два одночасні фото — обійти ліміт. Викликати всередині
// транзакції. Здача повертається з Assignment і Assignment.Course.
func lock(ctx context.Context, submissionID int64) (models.Submission, error) {
	// Спершу — спільний замок на завдання. Закриття, зміна дедлайну й видалення
	// беруть на нього виключний, тож здача, що вже прочитала «відкрито», не
	// проскочить після коміту закриття. Порядок замків (завдання → здача) той
	// самий, що й у видаленні завдання, — без взаємних блокувань. Id завдання
	// беремо підзапитом, а не з уже прочитаної здачі, як у PHP.
	if _, err := model.Query[models.Assignment]().
		WhereIn("id", db.Table("submissions").Select("assignment_id").WhereEq("id", submissionID)).
		SharedLock().
		First(ctx); err != nil {
		return models.Submission{}, err
	}

	return model.Query[models.Submission]().
		With("assignment.course").
		WhereEq("id", submissionID).
		LockForUpdate().
		First(ctx)
}

// lockCourseShared — спільний замок на курс здачі. Брати ПЕРЕД lock: порядок
// замків у всьому застосунку — курс → завдання → здача. Потрібен там, де далі
// читається шкала курсу (здача з оцінкою; повернення й оцінка викладачем у G6).
func lockCourseShared(ctx context.Context, submissionID int64) error {
	_, err := db.Select[int64](ctx, `select courses.id from courses
		join assignments on assignments.course_id = courses.id
		join submissions on submissions.assignment_id = assignments.id
		where submissions.id = ?
		for share of courses`, submissionID)

	return err
}

// assertOpen — AssertSubmissionOpenService: відповіді можна змінювати й здавати,
// лише поки здача в роботі, завдання відкрите, курс не в архіві й дедлайн не
// минув (або пізня здача дозволена).
func assertOpen(ctx context.Context, submission *models.Submission) error {
	if reason := StateOf(submission, date.Now(ctx)).BlockReason(); reason != "" {
		return input.Invalid("submission", reason)
	}

	return nil
}

// notFound — `abort_unless(..., 404)` у сервісах PHP.
func notFound() error {
	return &web.Error{Status: http.StatusNotFound}
}

// assertProblemInAssignment — FindSubmissionProblemService: задача з адреси має
// бути в завданні цієї здачі — інакше підстановкою чужого id можна було б
// зберегти відповідь до будь-якої задачі.
func assertProblemInAssignment(ctx context.Context, submission *models.Submission, problemID int64) error {
	exists, err := db.Table("assignment_problems").
		WhereEq("assignment_id", submission.AssignmentID).
		WhereEq("problem_id", problemID).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return notFound()
	}

	return nil
}
