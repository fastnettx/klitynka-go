package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/access"
	"app/actions/courses"
	"app/actions/gradebook"
	"app/models"
	"app/policies"
)

// ---- журнал ------------------------------------------------------------------

func TestGradebookShowsGradeStatusAndAverageFromSummedPercent(t *testing.T) {
	w := newGbWorld(t)
	first := w.issue(gbIssue{edit: func(a *models.Assignment) { a.DueAt = hoursLater(w, 72) }})
	second := w.issue(gbIssue{title: "Рівняння", items: []subItem{{w.number, 20}}})

	w.graded(w.attempt(w.student, first, 1), "9", "10", 11) // 90% → 11
	w.graded(w.attempt(w.student, second, 1), "0", "20", 1) // автоперевірка, 0%
	waiting := w.handIn(w.attempt(w.classmate, first, 1), false)

	book := w.book(w.teacher, "")

	if got := columnIDs(book); !slices.Equal(got, []int64{first.ID, second.ID}) {
		t.Fatalf("columns = %v", got)
	}
	if book.Assignments[0].MaxPoints != 10 || book.Assignments[1].MaxPoints != 20 {
		t.Fatalf("max points = %v, %v", book.Assignments[0].MaxPoints, book.Assignments[1].MaxPoints)
	}
	// Учні за абеткою.
	if got := rowIDs(book); !slices.Equal(got, []int64{w.student.ID, w.classmate.ID, w.other.ID, w.individual.ID}) {
		t.Fatalf("rows = %v", got)
	}

	cell := w.cell(book, w.student, first)
	if cell.Status != "graded" || *cell.Grade12 != 11 || *cell.Percent != 90 {
		t.Fatalf("graded cell = %+v", cell)
	}
	assertGrade(t, w.cell(book, w.student, second).Grade12, 1)
	if c := w.cell(book, w.classmate, first); c.Status != "submitted" || *c.SubmissionID != waiting.ID || c.Grade12 != nil {
		t.Fatalf("submitted cell = %+v", c)
	}
	if c := w.cell(book, w.other, first); c.Status != "assigned" || c.SubmissionID != nil {
		t.Fatalf("assigned cell = %+v", c)
	}

	// 9 + 0 з 10 + 20 = 30% → 3, а не середнє оцінок (11 + 1) / 2 = 6.
	average := w.row(book, w.student).Average
	if average == nil || *average != (gradebook.Summary{Score: 9, MaxScore: 30, Percent: 30, Grade: 3, Count: 2}) {
		t.Fatalf("average = %+v", average)
	}
	if w.row(book, w.classmate).Average != nil {
		t.Fatal("classmate has an average without graded work")
	}
	// Гола відповідь сторінки: числа — числами, порожні клітинки — null.
	w.gradebook(w.teacher, "").
		AssertProp("course", values{"id": w.course.ID, "title": w.course.Title, "status": "active"}).
		AssertProp("filters.group", nil).
		AssertProp("can.manageGradingScale", true).
		AssertProp("can.viewIndividuals", true).
		AssertProp("gradebook.students.0.cells.0.percent", 90).
		AssertProp("gradebook.students.0.average.grade_12", 3).
		AssertPropCount("groups", 2)
}

func TestMissedLateReworkAndNotIssuedCells(t *testing.T) {
	w := newGbWorld(t)
	missed := w.issue(gbIssue{title: "Пропущене", edit: func(a *models.Assignment) { a.DueAt = hoursLater(w, 1) }})
	late := w.issue(gbIssue{title: "Із запізненням", edit: func(a *models.Assignment) {
		a.DueAt, a.AllowLate = hoursLater(w, 1), true
	}})
	personal := w.issue(gbIssue{title: "Персональне", recipients: []models.User{w.classmate}})
	rework := w.issue(gbIssue{title: "Доопрацювання"})

	returned := w.returnIt(w.graded(w.attempt(w.student, rework, 1), "2", "10", 2), "") // 20% → 2

	w.client.Travel(2 * time.Hour)
	w.handIn(w.attempt(w.student, late, 1), true)

	book := w.book(w.teacher, "")

	if s := w.cell(book, w.student, missed).Status; s != "missing" {
		t.Fatalf("missed = %s", s)
	}
	if c := w.cell(book, w.student, late); c.Status != "submitted" || !c.IsLate {
		t.Fatalf("late = %+v", c)
	}
	if c := w.cell(book, w.student, personal); c != nil {
		t.Fatalf("not issued = %+v", c)
	}
	if s := w.cell(book, w.classmate, personal).Status; s != "assigned" {
		t.Fatalf("personal = %s", s)
	}

	// Учень виправляє — у журналі лишається оцінка поверненої спроби.
	c := w.cell(book, w.student, rework)
	if c.Status != "returned" || c.Attempt != 2 || *c.Grade12 != 2 || *c.SubmissionID != returned.ID {
		t.Fatalf("rework = %+v", c)
	}
}

func TestPartlyCheckedReturnKeepsThePreviousGrade(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{edit: func(a *models.Assignment) { a.AttemptsLimit = 3 }})

	w.returnIt(w.graded(w.attempt(w.student, assignment, 1), "2", "10", 2), "") // 20% → 2
	// Другу спробу повертають, не поставивши балів за розгорнуту — оцінки в неї немає.
	second := w.returnIt(w.attempt(w.student, assignment, 2), "4")
	if second.Percent != nil {
		t.Fatal("a partly checked return has a percent")
	}
	// Однокласниця має лише частково перевірену спробу: є бали, оцінки немає.
	w.returnIt(w.attempt(w.classmate, assignment, 1), "4")

	book := w.book(w.teacher, "")
	third := w.attempt(w.student, assignment, 3)

	c := w.cell(book, w.student, assignment)
	if c.Status != "returned" || *c.Grade12 != 2 || *c.Percent != 20 || *c.SubmissionID != second.ID || c.LatestSubmissionID != third.ID {
		t.Fatalf("cell = %+v", c)
	}
	if a := w.row(book, w.student).Average; a == nil || a.Grade != 2 {
		t.Fatalf("average = %+v", a)
	}

	partial := w.cell(book, w.classmate, assignment)
	if *partial.Score != 4 || partial.Percent != nil || partial.Grade12 != nil {
		t.Fatalf("partial = %+v", partial)
	}
	if w.row(book, w.classmate).Average != nil {
		t.Fatal("a partly checked return counts in the average")
	}
}

func TestUnsubmittedWorkInAClosedAssignmentIsMissing(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{})
	w.setAssignment(assignment, db.Values{"status": models.AssignmentClosed, "closed_at": w.client.Now()})

	if s := w.cell(w.book(w.teacher, ""), w.student, assignment).Status; s != "missing" {
		t.Fatalf("status = %s", s)
	}
}

func TestUnfinishedReworkInAClosedAssignmentKeepsThePreviousGrade(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{})
	w.returnIt(w.graded(w.attempt(w.student, assignment, 1), "2", "10", 2), "") // 20% → 2
	w.setAssignment(assignment, db.Values{"status": models.AssignmentClosed, "closed_at": w.client.Now()})

	c := w.cell(w.book(w.teacher, ""), w.student, assignment)
	if c.Status != "graded" || *c.Grade12 != 2 || c.Attempt != 2 {
		t.Fatalf("cell = %+v", c)
	}
}

func TestGradebookFiltersByGroupAndIndividuals(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{})
	onlyB := w.issue(gbIssue{title: "Лише для 8-Б", recipients: []models.User{w.other}})

	groupA := w.book(w.teacher, "?group="+itoa64(w.groupA.ID))
	if got := rowIDs(groupA); !slices.Equal(got, []int64{w.student.ID, w.classmate.ID}) {
		t.Fatalf("group A rows = %v", got)
	}
	// Завдання, якого не отримав жоден учень у рядках, колонкою не стає.
	if got := columnIDs(groupA); !slices.Equal(got, []int64{assignment.ID}) {
		t.Fatalf("group A columns = %v", got)
	}
	w.gradebook(w.teacher, "?group="+itoa64(w.groupA.ID)).AssertProp("filters.group", itoa64(w.groupA.ID))

	individuals := w.book(w.teacher, "?group=individual")
	if got := rowIDs(individuals); !slices.Equal(got, []int64{w.individual.ID}) {
		t.Fatalf("individual rows = %v", got)
	}

	// Хибне значення фільтра відкидається, як в інших фільтрах у адресі: показуються всі.
	w.gradebook(w.teacher, "?group=abc").AssertOK().AssertProp("filters.group", nil).AssertPropCount("gradebook.students", 4)
	if !slices.Contains(columnIDs(w.book(w.teacher, "")), onlyB.ID) {
		t.Fatal("an assignment of group B is missing from the whole course")
	}
}

func TestLimitedAssistantSeesOnlyOwnGroupsAndOthersAreForbidden(t *testing.T) {
	w := newGbWorld(t)
	w.issue(gbIssue{})
	assistant := assistantIn(t, w.client, w.course, w.groupB)

	if got := rowIDs(w.book(assistant, "")); !slices.Equal(got, []int64{w.other.ID}) {
		t.Fatalf("assistant rows = %v", got)
	}
	w.gradebook(assistant, "").
		AssertPropCount("groups", 1).
		AssertProp("groups.0.id", w.groupB.ID).
		AssertProp("can.manageGradingScale", false).
		AssertProp("can.viewIndividuals", false)
	if got := rowIDs(w.book(assistant, "?group="+itoa64(w.groupA.ID))); len(got) != 0 {
		t.Fatalf("assistant rows in group A = %v", got)
	}
	if got := rowIDs(w.book(assistant, "?group=individual")); len(got) != 0 {
		t.Fatalf("assistant individual rows = %v", got)
	}

	w.gradebook(w.student, "").AssertForbidden()
	w.gradebook(userWithRole(t, w.client, access.Teacher), "").AssertForbidden()
	as(w.client, w.student).Get(coursePath(w.course, "/gradebook/export")).AssertForbidden()
	w.client.Get(coursePath(w.course, "/gradebook")).AssertRedirect("/login")
}

// Журнал читається фіксованою кількістю запитів: більше учнів, завдань і спроб —
// стільки ж запитів (лічильник — QueryListener застосунку, як DB::getQueryLog у PHP).
func TestGradebookReadsWithAFixedNumberOfQueries(t *testing.T) {
	w := newGbWorld(t)
	first := w.issue(gbIssue{})
	w.graded(w.attempt(w.student, first, 1), "7", "10", 8)
	path := "?group=" + itoa64(w.groupA.ID)

	small := w.queries.count(func() { w.gradebook(w.teacher, path).AssertOK() })

	var last models.Assignment
	for i := range 3 {
		studentIn(t, w.client, w.course, &w.groupA)
		last = w.issue(gbIssue{title: "Завдання " + itoa64(int64(i+1))})
		w.graded(w.attempt(w.classmate, last, 1), "8", "10", 9)
	}
	w.returnIt(w.attempt(w.classmate, last, 1), "")

	large := w.queries.count(func() {
		w.gradebook(w.teacher, path).AssertOK().AssertPropCount("gradebook.students", 5).AssertPropCount("gradebook.assignments", 4)
	})

	if small == 0 || small != large {
		t.Fatalf("queries: %d with 2 students and 1 assignment, %d with 5 students and 4 assignments", small, large)
	}
}

// ---- CSV ---------------------------------------------------------------------

func TestExportWritesGradeAndPointsColumnsForExcel(t *testing.T) {
	w := newGbWorld(t)
	graded := w.issue(gbIssue{title: "Дроби"})
	w.issue(gbIssue{title: "Рівняння", edit: func(a *models.Assignment) { a.DueAt = hoursLater(w, 1) }})
	w.graded(w.attempt(w.student, graded, 1), "9.5", "10", 11) // 95% → 11
	w.client.Travel(2 * time.Hour)
	// Імʼя, що в таблиці стало б формулою.
	if _, err := db.Table("users").WhereEq("id", w.individual.ID).Update(w.client.Context(), db.Values{"name": `=HYPERLINK("http://x")`}); err != nil {
		t.Fatal(err)
	}

	res := as(w.client, w.teacher).Get(coursePath(w.course, "/gradebook/export?group="+itoa64(w.groupA.ID))).
		AssertOK().
		AssertHeader("Content-Type", "text/csv; charset=UTF-8").
		AssertHeader("Content-Disposition", `attachment; filename="zhurnal-kurs-`+itoa64(w.course.ID)+`-`+w.client.Now().Format("2006-01-02")+`.csv"`)

	// Байт у байт як fputcsv PHP-версії: BOM, `;`, лапки навколо полів із пробілом.
	want := "\uFEFF" +
		`Учень;Група;"Дроби — оцінка";"Дроби — бали";"Рівняння — оцінка";"Рівняння — бали";"Середня оцінка"` + "\n" +
		`"Андрій Бойко";8-А;11;"9,5 з 10";пропущено;;11` + "\n" +
		`"Віра Гнатюк";8-А;;;пропущено;;` + "\n"
	if res.Body != want {
		t.Fatalf("csv =\n%q\nwant\n%q", res.Body, want)
	}

	individuals := as(w.client, w.teacher).Get(coursePath(w.course, "/gradebook/export?group=individual")).AssertOK().Body
	wantIndividual := "\uFEFF" +
		`Учень;Група;"Дроби — оцінка";"Дроби — бали";"Рівняння — оцінка";"Рівняння — бали";"Середня оцінка"` + "\n" +
		`"'=HYPERLINK(""http://x"")";Індивідуально;;;пропущено;;` + "\n"
	if individuals != wantIndividual {
		t.Fatalf("csv =\n%q\nwant\n%q", individuals, wantIndividual)
	}

	// Гість — на вхід, як і з будь-якої сторінки кабінету.
	w.client.Get(coursePath(w.course, "/gradebook/export")).AssertRedirect("/login")
}

// ---- прогрес -----------------------------------------------------------------

func (w *gbWorld) topic(title string, position int32) models.Topic {
	topic := models.Topic{CourseID: w.course.ID, Title: title, Position: position}
	create(w.t, w.client, &topic)

	return topic
}

func TestProgressHasAverageOnTimeRateTopicsAndTimeline(t *testing.T) {
	w := newGbWorld(t)
	fractions := w.topic("Дроби", 1)
	equations := w.topic("Рівняння", 2)

	strong := w.issue(gbIssue{title: "Дроби 1", edit: func(a *models.Assignment) { a.TopicID = &fractions.ID }})
	weak := w.issue(gbIssue{title: "Рівняння 1", edit: func(a *models.Assignment) {
		a.TopicID, a.DueAt, a.AllowLate = &equations.ID, hoursLater(w, 1), true
	}})
	missed := w.issue(gbIssue{title: "Рівняння 2", edit: func(a *models.Assignment) { a.TopicID, a.DueAt = &equations.ID, hoursLater(w, 1) }})
	loose := w.issue(gbIssue{title: "Без теми"})
	w.issue(gbIssue{title: "Ще не здано"})

	w.graded(w.attempt(w.student, strong, 1), "10", "10", 12)
	w.client.Travel(2 * time.Hour)
	w.graded(w.handIn(w.attempt(w.student, weak, 1), true), "1", "10", 1) // 10% → 1, із запізненням
	w.client.Travel(time.Hour)
	w.graded(w.attempt(w.student, loose, 1), "7", "10", 8) // 70% → 8

	res := as(w.client, w.student).Get("/progress?course="+itoa64(w.course.ID)).
		AssertOK().
		AssertInertia("Progress/Show").
		AssertProp("courses", []values{{"id": w.course.ID, "title": w.course.Title}}).
		AssertProp("selected", w.course.ID).
		AssertProp("progress.student", values{"id": w.student.ID, "name": "Андрій Бойко"}).
		// 18 з 30 = 60% → 7.
		AssertProp("progress.average", values{"score": 18, "max_score": 30, "percent": 60, "grade_12": 7, "count": 3}).
		// Вчасно 2 з (3 здані + 1 пропущене); «ще не здано» без дедлайну не рахується.
		AssertProp("progress.on_time", values{"on_time": 2, "handed_in": 3, "missed": 1, "percent": 50}).
		AssertPropCount("progress.assignments", 5)

	progress := res.Prop[gradebook.Progress]("progress")
	var titles []any
	var levels []any
	for _, topic := range progress.Topics {
		if topic.Topic == nil {
			titles = append(titles, nil)
		} else {
			titles = append(titles, topic.Topic.Title)
		}
		if topic.Level == nil {
			levels = append(levels, nil)
		} else {
			levels = append(levels, *topic.Level)
		}
	}
	if !slices.Equal(titles, []any{"Дроби", "Рівняння", nil}) || !slices.Equal(levels, []any{"strong", "weak", nil}) {
		t.Fatalf("topics = %v, levels = %v", titles, levels)
	}
	// Пропущене в теми не йде: лише оцінені.
	if progress.Topics[1].Summary.Count != 1 {
		t.Fatalf("equations count = %d", progress.Topics[1].Summary.Count)
	}

	var timeline []string
	for _, point := range progress.Timeline {
		timeline = append(timeline, point.Title)
	}
	if !slices.Equal(timeline, []string{"Дроби 1", "Рівняння 1", "Без теми"}) {
		t.Fatalf("timeline = %v", timeline)
	}
	for _, item := range progress.Assignments {
		if item.Assignment.ID == missed.ID && item.Cell.Status != "missing" {
			t.Fatalf("missed = %s", item.Cell.Status)
		}
	}
}

func TestProgressIsVisibleToTheStudentAndStaffWhoSeeTheirGroup(t *testing.T) {
	w := newGbWorld(t)
	w.issue(gbIssue{})
	assistant := assistantIn(t, w.client, w.course, w.groupB)
	admin := userWithRole(t, w.client, access.Admin)
	stranger := userWithRole(t, w.client, access.Teacher)

	// CoursePolicy::viewProgress — та сама матриця, що в PHP-тесті.
	for _, c := range []struct {
		name    string
		viewer  models.User
		student models.User
		want    bool
	}{
		{"teacher", w.teacher, w.student, true},
		{"admin", admin, w.student, true},
		{"assistant, own group", assistant, w.other, true},
		{"student themselves", w.student, w.student, true},
		{"assistant, other group", assistant, w.student, false},
		{"assistant, individual", assistant, w.individual, false},
		{"classmate", w.classmate, w.student, false},
		{"teacher of another course", stranger, w.student, false},
		{"the teacher is not a student", w.teacher, w.teacher, false},
	} {
		viewer, err := policies.LoadCourseViewer(w.client.Context(), w.course.ID, c.viewer.ID)
		if err != nil {
			t.Fatal(err)
		}
		got, err := policies.CanViewProgress(w.client.Context(), viewer, w.course.ID, c.student.ID)
		if err != nil || got != c.want {
			t.Fatalf("%s: viewProgress = %v (%v), want %v", c.name, got, err, c.want)
		}
	}

	// Персонал бачить прогрес на картці учня; клітинки ведуть на перевірку здачі.
	student := func(user models.User) string { return coursePath(w.course, "/students/"+itoa64(user.ID)) }
	as(w.client, w.teacher).Get(student(w.student)).AssertOK().
		AssertProp("progress.student.id", w.student.ID).AssertPropCount("progress.assignments", 1)
	as(w.client, admin).Get(student(w.student)).AssertOK().AssertProp("progress.student.id", w.student.ID)
	as(w.client, assistant).Get(student(w.other)).AssertOK().AssertProp("progress.student.id", w.other.ID)
	// Чужого учня асистент не бачить зовсім (картка — 404, як у G3).
	as(w.client, assistant).Get(student(w.student)).AssertNotFound()
	as(w.client, w.classmate).Get(student(w.student)).AssertForbidden()

	// Сторінка прогресу показує лише власні курси учня: чужий id курсу — перший свій.
	other := courseOf(t, w.client, stranger, "Геометрія")
	as(w.client, w.student).Get("/progress?course="+itoa64(other.ID)).AssertOK().
		AssertProp("selected", w.course.ID).AssertProp("progress.student.id", w.student.ID)
	// Хто ніде не вчиться — порожня сторінка.
	as(w.client, w.teacher).Get("/progress").AssertOK().
		AssertProp("courses", []values{}).AssertProp("selected", nil).AssertProp("progress", nil)
}

// ---- шкала -------------------------------------------------------------------

// gradedInCourse — оцінена здача іншого курсу чи без коду видачі: 8 з 10, 80% → 9.
func (w *gbWorld) gradedInCourse(course models.Course, student models.User) models.Submission {
	w.t.Helper()
	assignment := models.Assignment{
		CourseID: course.ID, Title: "Інше", Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: new(w.client.Now()), AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
	}
	create(w.t, w.client, &assignment)
	submission := models.Submission{
		AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionGraded, Attempt: 1,
		SubmittedAt: new(w.client.Now()), GradedAt: new(w.client.Now()),
		Score: new(numeric.FromInt(8)), MaxScore: new(numeric.FromInt(10)), Percent: new(numeric.FromInt(80)), Grade12: new(int16(9)),
	}
	create(w.t, w.client, &submission)

	return submission
}

func TestChangingTheScaleRecalculatesGradesOfTheCourse(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{})
	submission := w.graded(w.attempt(w.student, assignment, 1), "8", "10", 9) // 80% → 9
	otherWork := w.gradedInCourse(courseOf(t, w.client, w.teacher, "Геометрія"), w.student)

	settings := func() string { return coursePath(w.course, "?tab=settings") }
	as(w.client, w.teacher).Get(settings()).AssertOK().
		AssertProp("can.viewGradebook", true).
		AssertProp("can.manageGradingScale", true).
		AssertProp("gradingScale.is_custom", false).
		AssertProp("gradingScale.thresholds.0", values{"grade": 12, "min": 96}).
		AssertProp("gradingScale.thresholds.11", values{"grade": 1, "min": 0})

	// Строгіша шкала: 80% тепер лише 7.
	res := w.putScale(w.teacher, strictMins...).AssertValid().AssertInertia("Courses/Show").
		AssertProp("gradingScale.is_custom", true).
		AssertProp("gradingScale.thresholds.5", values{"grade": 7, "min": 80}).
		AssertProp("gradingScale.default_thresholds.5", values{"grade": 7, "min": 60})
	assertFlash(t, w.client, res, "toast", "Шкалу збережено. Оцінки курсу перераховуються.")

	assertGrade(t, w.grade(submission), 7)
	if p := w.client.Find[models.Submission](submission.ID).Percent; p == nil || p.Float64() != 80 {
		t.Fatalf("percent changed: %v", p)
	}
	assertGrade(t, w.grade(otherWork), 9) // інший курс не чіпається
	assertGrade(t, w.cell(w.book(w.teacher, ""), w.student, assignment).Grade12, 7)

	// Друга зміна править ту саму шкалу курсу, а не створює ще одну.
	w.putScale(w.teacher, standardMins...).AssertValid().AssertProp("gradingScale.is_custom", false)
	w.client.AssertDatabaseCount("grading_scales", 2)
	assertGrade(t, w.grade(submission), 9)
}

// Два перерахунки одного курсу не йдуть одночасно: зайнятий замок курсу повертає
// завдання в чергу (WithoutOverlapping у PHP).
func TestRecalculationsOfOneCourseDoNotOverlap(t *testing.T) {
	w := newGbWorld(t)
	job := gradebook.RecalculateCourseGrades{CourseID: w.course.ID}
	lock := cache.Lock("recalculate-course-grades:"+itoa64(w.course.ID), time.Minute)
	if ok, err := lock.Acquire(w.client.Context()); err != nil || !ok {
		t.Fatalf("lock: %v %v", ok, err)
	}

	w.client.Attempt(job).AssertReleasedAfter(5 * time.Second)

	if _, err := lock.Release(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	w.client.Attempt(job).AssertSucceeded()
	// Перерахунок іншого курсу замок не тримає.
	w.client.Attempt(gradebook.RecalculateCourseGrades{CourseID: w.course.ID + 1000}).AssertSucceeded()
}

func TestRecalculationSkipsWorkWithoutPercentAndOtherCourses(t *testing.T) {
	w := newGbWorld(t)
	assignment := w.issue(gbIssue{})
	graded := w.graded(w.attempt(w.student, assignment, 1), "8", "10", 9)
	partial := w.returnIt(w.attempt(w.classmate, assignment, 1), "4")
	otherWork := w.gradedInCourse(courseOf(t, w.client, w.teacher, "Геометрія"), w.student)

	queuetest.New(w.client)
	w.putScale(w.teacher, strictMins...).AssertValid()
	assertGrade(t, w.grade(graded), 9) // чекає на черзі

	w.client.Attempt(gradebook.RecalculateCourseGrades{CourseID: w.course.ID}).AssertSucceeded()

	assertGrade(t, w.grade(graded), 7)
	if got := w.grade(partial); got != nil {
		t.Fatalf("partial return got a grade %d", *got)
	}
	assertGrade(t, w.grade(otherWork), 9)
}

func TestCourseScaleFollowsTheCourseToANewTeacher(t *testing.T) {
	w := newGbWorld(t)
	w.putScale(w.teacher, strictMins...).AssertValid()
	course := w.client.Find[models.Course](w.course.ID)
	if course.GradingScaleID == nil {
		t.Fatal("the course has no own scale")
	}
	scaleID := *course.GradingScaleID

	successor := userWithRole(t, w.client, access.Teacher)
	if _, err := db.Table("courses").WhereEq("id", course.ID).Update(w.client.Context(), db.Values{"teacher_id": successor.ID}); err != nil {
		t.Fatal(err)
	}
	course = w.client.Find[models.Course](w.course.ID)
	if err := courses.SyncTeacher(w.client.Context(), &course); err != nil {
		t.Fatal(err)
	}

	scale := w.client.Find[models.GradingScale](scaleID)
	if scale.OwnerID == nil || *scale.OwnerID != successor.ID {
		t.Fatalf("scale owner = %v, want %d", scale.OwnerID, successor.ID)
	}

	// Акаунт попереднього викладача видаляють — шкала курсу лишається.
	if _, err := model.Query[models.User]().WhereEq("id", w.teacher.ID).Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	if id := w.client.Find[models.Course](w.course.ID).GradingScaleID; id == nil || *id != scaleID {
		t.Fatalf("grading_scale_id = %v, want %d", id, scaleID)
	}
}

func TestScaleMustRiseWithTheGradeAndStartAtZero(t *testing.T) {
	w := newGbWorld(t)

	w.putScale(w.teacher, 96, 90, 90, 76, 68, 60, 52, 44, 36, 26, 16, 0).
		AssertInvalidMessage("thresholds", "Each higher grade needs a higher minimum percent.")
	w.putScale(w.teacher, 96, 90, 84, 76, 68, 60, 52, 44, 36, 26, 16, 5).
		AssertInvalidMessage("thresholds", "Grade 1 must start at 0%.")
	w.putScale(w.teacher, standardMins[1:]...).AssertInvalid("thresholds")
	w.putScale(w.teacher, 101, 90, 84, 76, 68, 60, 52, 44, 36, 26, 16, 0).AssertInvalid("thresholds.0.min")

	rows := thresholds(standardMins...)
	rows[1]["grade"] = 12
	put(as(w.client, w.teacher).From(coursePath(w.course, "?tab=settings")), coursePath(w.course, "/grading-scale"),
		values{"thresholds": rows}).AssertInvalid("thresholds.0.grade", "thresholds.1.grade")

	if id := w.client.Find[models.Course](w.course.ID).GradingScaleID; id != nil {
		t.Fatalf("grading_scale_id = %d", *id)
	}
}

func TestOnlyTheTeacherOrAdminChangesTheScaleOfAnActiveCourse(t *testing.T) {
	w := newGbWorld(t)
	assistant := assistantIn(t, w.client, w.course)

	// Асистент бачить журнал, але не шкалу: вкладки налаштувань у нього немає.
	as(w.client, assistant).Get(coursePath(w.course, "?tab=settings")).AssertOK().
		AssertProp("can.viewGradebook", true).
		AssertProp("can.manageGradingScale", false).
		AssertPropMissing("gradingScale")
	as(w.client, w.student).Get(coursePath(w.course)).AssertOK().
		AssertProp("can.viewGradebook", false).
		AssertPropMissing("gradingScale")

	w.putScale(assistant, standardMins...).AssertForbidden()
	w.putScale(w.student, standardMins...).AssertForbidden()
	w.putScale(userWithRole(t, w.client, access.Teacher), standardMins...).AssertForbidden()
	w.putScale(userWithRole(t, w.client, access.Admin), standardMins...).AssertValid()

	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}
	w.putScale(w.teacher, standardMins...).
		AssertInvalidMessage("thresholds", "The course is archived. Its grading scale can no longer be changed.")
}

// ---- зміна шкали проти оцінювання ----------------------------------------------

// Гарантія плану: оцінка за старою шкалою не записується після перерахунку.
//
// Справжньої паралельності в go test немає: тест — одна незакомітчена транзакція, дії —
// savepoint-и, тож друга не може чекати на замок першої. Серіалізацію дає Postgres:
// зміна шкали бере курс FOR UPDATE, а оцінювання (здача з автоперевіркою, оцінка
// викладачем, повернення) бере курс FOR SHARE ПЕРШИМ і лише тоді читає шкалу. Тому
// будь-яке оцінювання опиняється або цілком до зміни шкали, або цілком після, а
// перерахунок іде вже після коміту зміни. Тут перевіряємо кожен із цих порядків і
// те, що перерахунок виправляє оцінку, поставлену за старою шкалою до нього, —
// хоч би коли він виконався, — і сам читає чинну шкалу, а не ту, з якою його поставили.
func TestScaleChangeAndGradingAtTheSameTime(t *testing.T) {
	// autograded — завдання з двох числових задач 4 + 1 бал: учень здає правильну
	// першу й хибну другу, тобто 80% (системна шкала — 9, строга — 7).
	autograded := func(w *gbWorld) models.Submission {
		assignment := w.issue(gbIssue{items: []subItem{{w.number, 4}, {w.extra, 1}}, recipients: []models.User{w.student}})
		submission := w.attempt(w.student, assignment, 1)
		answer := func(problem models.Problem, value string) {
			fetch(as(w.client, w.student)).PutBody(subAnswerPath(submission, problem), "application/json",
				encode(values{"value": value})).AssertNoContent()
		}
		answer(w.number, "3/4")
		answer(w.extra, "5")
		post(as(w.client, w.student).From(subPath(submission)), subPath(submission, "/submit"), nil).
			AssertProp("submission.percent", 80)

		return submission
	}

	t.Run("grading commits first, then the scale changes", func(t *testing.T) {
		w := newGbWorld(t)
		submission := autograded(w)
		assertGrade(t, w.grade(submission), 9)

		w.putScale(w.teacher, strictMins...).AssertValid()

		assertGrade(t, w.grade(submission), 7)
	})

	t.Run("the scale changes first, then grading", func(t *testing.T) {
		w := newGbWorld(t)
		w.putScale(w.teacher, strictMins...).AssertValid()

		assertGrade(t, w.grade(autograded(w)), 7)
	})

	t.Run("grading between the scale change and the recalculation", func(t *testing.T) {
		w := newGbWorld(t)
		queued := queuetest.New(w.client)
		// Оцінка за старою шкалою, закомітчена до того, як зміна шкали взяла курс.
		before := w.graded(w.attempt(w.student, w.issue(gbIssue{title: "Раніше"}), 1), "8", "10", 9)

		w.putScale(w.teacher, strictMins...).AssertValid()
		queued.AssertPushedTimes[gradebook.RecalculateCourseGrades](1)
		queued.AssertPushed(func(job queuetest.Job[gradebook.RecalculateCourseGrades]) bool {
			return job.Job.CourseID == w.course.ID
		})
		// Перерахунок ще в черзі, а оцінювання вже читає нову шкалу.
		after := autograded(w)
		assertGrade(t, w.grade(after), 7)
		assertGrade(t, w.grade(before), 9)

		w.client.Attempt(queued.Pushed[gradebook.RecalculateCourseGrades]()[0].Job).AssertSucceeded()

		assertGrade(t, w.grade(before), 7)
		assertGrade(t, w.grade(after), 7)
	})

	t.Run("a late recalculation uses the scale current when it runs", func(t *testing.T) {
		w := newGbWorld(t)
		queued := queuetest.New(w.client)
		submission := autograded(w)

		// Дві зміни поспіль: перший перерахунок виконується вже після другої зміни.
		// М'якша шкала дає 80% оцінку 10.
		w.putScale(w.teacher, strictMins...).AssertValid()
		w.putScale(w.teacher, 96, 90, 80, 76, 68, 60, 52, 44, 36, 26, 16, 0).AssertValid()
		jobs := queued.Pushed[gradebook.RecalculateCourseGrades]()
		if len(jobs) != 2 {
			t.Fatalf("pushed %d recalculations, want 2", len(jobs))
		}

		w.client.Attempt(jobs[0].Job).AssertSucceeded()
		assertGrade(t, w.grade(submission), 10) // за чинною, а не за строгою (7), з якою його поставили
	})
}

func TestEmptyGradebookAndProgressAreEmptyLists(t *testing.T) {
	w := newGbWorld(t)
	empty := courseOf(t, w.client, w.teacher, "Порожній")

	as(w.client, w.teacher).Get(coursePath(empty, "/gradebook")).AssertOK().
		AssertProp("gradebook", values{"assignments": []any{}, "students": []any{}}).
		AssertProp("groups", []any{})
	want := "\uFEFF" + "Учень;Група;\"Середня оцінка\"\n"
	if body := as(w.client, w.teacher).Get(coursePath(empty, "/gradebook/export")).AssertOK().Body; body != want {
		t.Fatalf("csv = %q", body)
	}

	as(w.client, w.student).Get("/progress").AssertOK().
		AssertProp("progress.average", nil).
		AssertProp("progress.on_time", values{"on_time": 0, "handed_in": 0, "missed": 0, "percent": nil}).
		AssertProp("progress.topics", []any{}).
		AssertProp("progress.timeline", []any{}).
		AssertProp("progress.assignments", []any{})
}
