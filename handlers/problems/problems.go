// Package problems — банк задач: список із фільтрами, редактор, збереження й видалення.
package problems

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/handlers/problemroute"
	"app/models"
	"app/policies"
)

const perPage = 15

// Index — свій банк. Фільтри — з адреси, щоб посилання й «Назад» їх зберігали.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewProblems()); err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	difficulty, _ := strconv.Atoi(query.Get("difficulty"))
	tags := query["tags[]"]
	if tag := query.Get("tag"); tag != "" {
		tags = append(tags, tag)
	}
	archived := query.Get("archived") == "1" || query.Get("archived") == "true"
	filter := problems.NewFilter(query.Get("search"), query.Get("subject"), query.Get("answer_type"), difficulty, tags, archived)

	userID := models.CurrentUser(r).ID
	page, err := problems.Index(r, userID, filter, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	allTags, err := problems.Tags(r, userID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Problems/Index", inertia.Props{
		"problems": page,
		"filters":  filter,
		"tags":     allTags,
	})
}

// Create — порожній редактор нової задачі.
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateProblem()); err != nil {
		return web.Fail(err)
	}

	return editor(r, nil)
}

// Show — редактор задачі (власник або адміністратор банку).
func Show(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}

	detail, err := problems.Show(r, &problem)
	if err != nil {
		return web.Fail(err)
	}

	return editor(r, &detail)
}

func editor(r *web.Request, problem *problems.Detail) *web.Response {
	tags, err := problems.Tags(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Problems/Editor", inertia.Props{
		"problem": problem,
		"tags":    tags,
	})
}

// Form — поля задачі. Зміна — повна заміна, тож бали й теги надсилаються завжди.
type Form struct {
	Title         *string           `json:"title"`
	Subject       models.Subject    `json:"subject"`
	Statement     string            `json:"statement"`
	Solution      *string           `json:"solution"`
	AnswerType    models.AnswerType `json:"answer_type"`
	AnswerSpec    any               `json:"answer_spec"`
	DefaultPoints *int16            `json:"default_points"`
	Difficulty    *int16            `json:"difficulty"`
	Tags          []string          `json:"tags"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(120)),
		rule.Field(&f.Subject, rule.Required, rule.In(models.Subjects...)),
		rule.Field(&f.Statement, rule.Required, rule.Max(10000)),
		rule.Field(&f.Solution, rule.Max(10000)),
		rule.Field(&f.AnswerType, rule.Required, rule.In(models.AnswerTypes...)),
		rule.Field(&f.AnswerSpec, rule.Present, specShape{}),
		rule.Field(&f.DefaultPoints, rule.Required, rule.Between[int16](1, 100)),
		rule.Field(&f.Difficulty, rule.Between[int16](1, 5)),
		rule.Field(&f.Tags,
			rule.Present,
			rule.Max(10).Message("Use no more than 10 tags."),
			rule.Each(rule.Max(30).Message("A tag must be at most 30 characters.")),
		),
	)
}

// specShape — answer_spec має бути обʼєктом або списком; null теж відмова.
type specShape struct{}

func (specShape) Implicit() bool { return true }

func (specShape) Validate(_ context.Context, field validation.Field) error {
	switch field.Value.(type) {
	case map[string]any, []any:
		return nil
	}
	if field.Value == nil && field.Input() != nil {
		if _, sent := field.Input()["answer_spec"]; !sent {
			return nil // відсутність ловить rule.Present
		}
	}

	return field.Fail("The answer spec field must be an array.")
}

func (f *Form) fields() problems.Fields {
	return problems.Fields{
		Title: f.Title, Subject: f.Subject, Statement: f.Statement, Solution: f.Solution,
		AnswerType: f.AnswerType, AnswerSpec: f.AnswerSpec, DefaultPoints: *f.DefaultPoints,
		Difficulty: f.Difficulty, Tags: f.Tags,
	}
}

// Store — нова задача; далі редактор, де вже можна додати рисунки.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateProblem()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	problem, err := problems.Create(r, models.CurrentUser(r).ID, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Задачу збережено. Тепер можна додати малюнки.")

	return web.Redirect(problemroute.Path(problem.ID))
}

// Update — повна заміна полів; власник лишається тим самим (і коли править адміністратор).
func Update(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := problems.Update(r, &problem, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

// Destroy — лише з архіву й лише задачу, якої немає в завданнях.
func Destroy(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}

	if err := problems.Delete(r, &problem); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Задачу видалено")

	return web.Back()
}
