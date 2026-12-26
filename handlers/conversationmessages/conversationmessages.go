// Package conversationmessages — повідомлення в розмові: надіслати й прибрати своє.
package conversationmessages

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	actions "app/actions/conversations"
	"app/attachments"
	"app/handlers/conversations"
	"app/models"
)

const wrongType = "Upload a JPG, PNG or WebP photo."

// Form — текст і до трьох фото. Перевіряємо і розширення, і справжній вміст файла.
type Form struct {
	Body   string        `json:"body"`
	Photos []*web.Upload `json:"photos"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Max(actions.MaxLength)),
		rule.Field(&f.Photos,
			rule.Max(actions.MaxPhotos).Message("A message can have at most 3 photos."),
			rule.Each(
				rule.Bail,
				rule.Mimes(attachments.ImageMimes...).Message(wrongType),
				rule.Func(func(_ context.Context, field validation.Field) error {
					if upload, ok := field.Value.(*web.Upload); ok && !attachments.IsImage(upload) {
						return field.Fail(wrongType)
					}
					return nil
				}),
				rule.Max(attachments.PhotoMaxKilobytes).Message("The photo must be at most 10 MB."),
			),
		),
	)
}

// Store — пишуть учень і персонал курсу, поки учень у курсі, а курс активний.
func Store(r *web.Request) *web.Response {
	conversation, viewer, err := conversations.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.Send(r, &conversation, viewer, models.CurrentUser(r), form.Body, form.Photos); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(conversations.Path(conversation.ID))
}

// Destroy — своє повідомлення, протягом 15 хвилин.
func Destroy(r *web.Request) *web.Response {
	conversation, viewer, err := conversations.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	messageID, err := strconv.ParseInt(r.PathValue("message"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: 404})
	}

	if err := actions.Remove(r, &conversation, viewer, messageID, date.Now(r)); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(conversations.Path(conversation.ID))
}
