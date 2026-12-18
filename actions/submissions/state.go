// Package submissions — здачі учня: екран розвʼязування, автозбереження, фото,
// здача, автоперевірка й оцінка, кабінет «Сьогодні». Порт App\Services\Submission
// і App\Support\SubmissionState PHP-версії.
package submissions

import (
	"time"

	"app/models"
)

// Messages of SubmissionState::blockReason — англійською, перекладає фронтенд.
const (
	courseArchived   = "The course is archived."
	assignmentClosed = "The assignment is closed."
	alreadySubmitted = "The work is already submitted."
	deadlinePassed   = "The deadline has passed."
)

// State — що зараз можна зі здачею: працювати над нею, чи вона пропущена, чи
// можна показати правильні відповіді. Рахується з дедлайну щоразу, а не
// зберігається: якщо викладач перенесе дедлайн, усе зміниться само.
//
// Здача має бути з Assignment і Assignment.Course.
type State struct {
	submission *models.Submission
	now        time.Time
}

// StateOf — SubmissionState::of.
func StateOf(submission *models.Submission, now time.Time) State {
	return State{submission: submission, now: now}
}

func (s State) assignment() *models.Assignment { return s.submission.Assignment }

// DeadlinePassed — дедлайн є, і зараз уже пізніше (строго).
func (s State) DeadlinePassed() bool {
	due := s.assignment().DueAt
	return due != nil && s.now.After(*due)
}

// IsMissed — дедлайн минув, і пізно здавати не можна. Незданна чернетка не
// здається сама — завдання просто «пропущено» (рішення замовника, розділ 7). На
// повернену роботу дедлайн не діє: її можна здати, доки завдання відкрите
// (рішення замовника, розділ 8).
func (s State) IsMissed() bool {
	return isInWork(s.submission) && !isRework(s.submission) && s.DeadlinePassed() && !s.assignment().AllowLate
}

// BlockReason — причина, чому зараз не можна змінювати відповіді чи здавати, або "".
func (s State) BlockReason() string {
	switch {
	case s.assignment().Course.Status != models.CourseActive:
		return courseArchived
	case s.assignment().Status != models.AssignmentPublished:
		return assignmentClosed
	case !isInWork(s.submission):
		return alreadySubmitted
	case s.IsMissed():
		return deadlinePassed
	}

	return ""
}

func (s State) AcceptsWork() bool { return s.BlockReason() == "" }

// AnswersVisible — чи можна показати учню правильні відповіді. «Після дедлайну» —
// коли дедлайн минув і пізно здавати не можна; без дедлайну чи з пізньою здачею —
// коли завдання закрито: так відповіді не дійдуть до тих, хто ще може здати
// (рішення замовника, розділ 7). Тому й незданій роботі — лише після закриття:
// викладач може перенести дедлайн, і пропущене знову прийматиметься.
//
// latest — остання спроба того самого завдання (може бути й ця сама). Стара
// спроба показує відповіді лише тоді, коли їх показує остання: інакше учень
// підглянув би їх, поки виправляє повернену роботу.
func (s State) AnswersVisible(latest *models.Submission) bool {
	assignment := s.assignment()

	switch assignment.ShowAnswersAfter {
	case models.ShowAnswersAfterGrade:
		return latest.Status == models.SubmissionGraded
	case models.ShowAnswersAfterDue:
		return assignment.Status == models.AssignmentClosed ||
			(s.DeadlinePassed() && !assignment.AllowLate && !isInWork(latest))
	}

	return false
}

// isRework — повторна спроба після повернення на доопрацювання.
func isRework(submission *models.Submission) bool { return submission.Attempt > 1 }

// isInWork — учень ще працює: можна змінювати відповіді й здавати. Повернена
// спроба (`returned`) — уже історія: учень працює над наступною.
func isInWork(submission *models.Submission) bool {
	return submission.Status == models.SubmissionAssigned || submission.Status == models.SubmissionInProgress
}

// isGraded — бали й оцінку видно: оцінена або повернена (учень бачить, за що повернули).
func isGraded(submission *models.Submission) bool {
	return submission.Status == models.SubmissionGraded || submission.Status == models.SubmissionReturned
}
