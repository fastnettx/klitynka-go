// Package input — відмова через порушене бізнес-правило як помилка під полем форми.
// Дія повертає її як звичайний error, обробник віддає web.Fail(err): людина бачить
// текст біля поля, як після невдалої валідації.
package input

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Invalid — помилка під полем field з англійським текстом, який перекладає фронтенд.
func Invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
