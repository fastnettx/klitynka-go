// Package googlecallbacks приймає повернення від Google — і для входу, і для привʼязки
// до свого акаунта: Google знає лише одну адресу повернення. Вбудований вхід через Google
// зберігає провайдера в колонках users і не вміє привʼязувати, тож поверх social.User —
// таблиця social_accounts, як у PHP-версії.
package googlecallbacks

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Намір привʼязати Google живе в сесії недовго: кинута на півдорозі привʼязка не має
// перетворити наступний вхід через Google на привʼязку.
const (
	linkKey = "google.link"
	linkTTL = 10 * time.Minute
)

type linkIntent struct {
	UserID int64     `json:"user_id"`
	Until  time.Time `json:"until"`
}

// RememberLink позначає, що наступне повернення від Google — привʼязка для userID.
func RememberLink(r *web.Request, userID int64) {
	r.Session().Put(linkKey, linkIntent{UserID: userID, Until: date.Now(r).Add(linkTTL)})
}

// ForgetLink скасовує незавершену привʼязку перед входом.
func ForgetLink(r *web.Request) {
	r.Session().Forget(linkKey)
}

var errOtherGoogleLinked = errors.New("another google account is linked to this user")

func Show(r *web.Request) *web.Response {
	intent, linking := r.Session().Pull[linkIntent](linkKey)
	linking = linking && date.Now(r).Before(intent.Until)
	current := models.CurrentUser(r)

	// Вхід, початий гостем, не має підмінити сесію, у яку вже увійшли в іншій вкладці.
	if !linking && current != nil {
		return web.RedirectRoute("dashboard")
	}

	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		if linking {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	if linking {
		return link(r, current, intent.UserID, profile)
	}

	user, err := findOrCreateUser(r, profile)
	if errors.Is(err, errOtherGoogleLinked) {
		inertia.Flash(r, "status", "До цього акаунта вже привʼязаний інший Google-акаунт. Увійдіть ним або паролем.")
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "status", "Google не підтвердив вашу пошту. Увійдіть паролем.")
		return web.RedirectRoute("login")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func link(r *web.Request, current *models.User, userID int64, profile *social.Profile) *web.Response {
	if current == nil || current.ID != userID {
		return web.RedirectRoute("login")
	}

	owner, err := accountOwner(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case owner == current.ID:
		return web.RedirectRoute("dashboard").With("status", "Google уже привʼязано.")
	case owner != 0:
		return web.RedirectRoute("dashboard").With("status", "Цей Google-акаунт привʼязаний до іншого користувача.")
	}

	account := newAccount(current.ID, profile)
	if err := model.Create(r, &account); err != nil {
		if db.IsUniqueViolation(err) {
			return web.RedirectRoute("dashboard").With("status", "У вас уже привʼязаний інший Google-акаунт.")
		}
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard").With("status", "Google привʼязано.")
}

func accountOwner(ctx context.Context, profile *social.Profile) (int64, error) {
	account, err := model.Query[models.SocialAccount]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return account.UserID, err
}

func newAccount(userID int64, profile *social.Profile) models.SocialAccount {
	account := models.SocialAccount{UserID: userID, Provider: profile.Provider, ProviderID: profile.ID}
	if profile.Email != "" {
		account.Email = &profile.Email
	}
	if profile.Avatar != "" {
		account.AvatarURL = &profile.Avatar
	}
	return account
}

func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	ownerID, err := accountOwner(ctx, profile)
	if err != nil {
		return nil, err
	}
	if ownerID != 0 {
		user, err := model.Find[models.User](ctx, ownerID)
		return &user, err
	}

	// Привʼязка за поштою — лише за підтвердженою Google-ом адресою.
	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	var user models.User
	err = db.Transaction(ctx, func(ctx context.Context) error {
		user, err = model.Query[models.User]().WhereEq("email", email).LockForUpdate().First(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			now := date.Now(ctx)
			user = models.User{Name: cmp.Or(profile.Name, email), Email: email, EmailVerifiedAt: &now}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			linked, err := model.Query[models.SocialAccount]().
				WhereEq("user_id", user.ID).
				WhereEq("provider", profile.Provider).
				Exists(ctx)
			if err != nil {
				return err
			}
			if linked {
				return errOtherGoogleLinked
			}
			if user.EmailVerifiedAt == nil {
				// Хтось міг зареєструватися з чужою поштою й своїм паролем: такий пароль прибираємо.
				if err := model.Update(ctx, &user, db.Values{"password": nil, "email_verified_at": date.Now(ctx)}); err != nil {
					return err
				}
			}
		}

		account := newAccount(user.ID, profile)
		return model.Create(ctx, &account)
	})
	if db.IsUniqueViolation(err) {
		// Два одночасні повернення: друге бачить рядок першого.
		return nil, errOtherGoogleLinked
	}

	return &user, err
}
