package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// Відповідність (G14): задача в банку, відповідь учня й частковий бал.

const matchingSpec = `{"rows":["$2^2$","$3^2$","$4^2$"],"options":["4","9","16","8","6"],"correct":[0,1,2]}`

func TestTeacherCreatesAMatchingProblem(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	spec := func(rows, options, correct any) values {
		return problemPayload(values{"answer_type": "matching", "answer_spec": values{"rows": rows, "options": options, "correct": correct}})
	}
	options := []string{"4", "9", "16", "8", "6"}

	post(as(client, teacher), "/problems", spec([]string{" перший ", "другий", "третій"}, options, []int{0, 1, 2})).
		AssertValid().
		AssertProp("problem.answer_type", "matching").
		AssertProp("problem.answer_spec.rows", []string{"перший", "другий", "третій"}).
		AssertProp("problem.answer_spec.correct", []int{0, 1, 2})

	for _, c := range []struct {
		rows, correct any
		field, text   string
	}{
		{[]string{"один"}, []int{0}, "answer_spec.rows", "Add from 2 to 5 rows."},
		{[]string{"один", " "}, []int{0, 1}, "answer_spec.rows", "Every row needs text."},
		{[]string{"один", strings.Repeat("я", 501)}, []int{0, 1}, "answer_spec.rows", "A row is too long."},
		{[]string{"один", "два"}, []int{0}, "answer_spec.correct", "Mark the correct option for every row."},
		{[]string{"один", "два"}, []any{0, nil}, "answer_spec.correct", "Mark the correct option for every row."},
	} {
		assertOnlyMessage(t, post(as(client, teacher), "/problems", spec(c.rows, options, c.correct)), c.field, c.text)
	}
	client.AssertDatabaseCount("problems", 1)
}

func TestMatchingAnswerGetsAPointPerRow(t *testing.T) {
	w := newSubWorld(t)
	problem := w.problem(models.AnswerMatching, matchingSpec)
	assignment := w.issue(nil, subItem{problem, 3})
	submission := w.submissionOf(assignment, w.student)

	// До здачі учень бачить рядки й варіанти, але не правильні пари.
	page := w.show(w.student, submission).AssertOK().
		AssertPropCount("submission.problems.0.rows", 3).
		AssertPropCount("submission.problems.0.options", 5).
		AssertProp("submission.problems.0.correct_answer", nil)
	if strings.Contains(page.Body, `"correct":[`) {
		t.Error("правильні пари потрапили в props до здачі")
	}

	w.answer(w.student, submission, problem, []any{0, 1, 4}).AssertNoContent()
	w.submit(w.student, submission).
		AssertProp("submission.problems.0.answer.result", "partial").
		AssertProp("submission.problems.0.answer.points", 2).
		AssertProp("submission.problems.0.correct_answer.correct", []int{0, 1, 2})
	w.client.AssertDatabaseHas("answers", db.Values{"submission_id": submission.ID, "auto_result": "partial"})
}
