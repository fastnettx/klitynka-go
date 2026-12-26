// Package messagereports — скарга на повідомлення в розмові; розглядає адміністратор.
package messagereports

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	actions "app/actions/conversations"
	"app/handlers/conversations"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(actions.MaxReasonLength)))
}

// Store — поскаржитися може кожен, хто бачить розмову (і батьки), на чуже повідомлення.
func Store(r *web.Request) *web.Response {
	conversation, _, err := conversations.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	messageID, err := strconv.ParseInt(r.PathValue("message"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: 404})
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Report(r, &conversation, messageID, models.CurrentUser(r).ID, form.Reason); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Скаргу надіслано адміністратору.")

	return web.Redirect(conversations.Path(conversation.ID))
}
