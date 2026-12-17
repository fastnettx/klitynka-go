package greetings

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Форма прототипу G0: перевіряє, що помилка валідації повертається у форму Inertia
// біля поля, а успіх — флеш-повідомленням після редіректу.
type Greeting struct {
	Name string `json:"name"`
}

func (f *Greeting) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Greeting]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Name == "адмін" {
		return web.Invalid("name", "name_reserved")
	}

	return web.Back().With("status", "Вітаємо, "+form.Name+"!")
}
