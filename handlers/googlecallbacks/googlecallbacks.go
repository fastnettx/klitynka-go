// Package googlecallbacks приймає повернення від Google — і для входу, і для привʼязки
// до свого акаунта: Google знає лише одну адресу повернення. Вбудований вхід через Google
// зберігає провайдера в колонках users і не вміє привʼязувати, тож поверх social.User —
// таблиця social_accounts, як у PHP-версії. Помилки — коди GoogleAuthError у флеші
// google_error; текст для людини дає фронтенд.
package googlecallbacks

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/accounts"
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

// Redirect веде на Google з вибором акаунта. Якщо Google не налаштовано, повертає
// на сторінку, звідки почали (login чи profile), з кодом помилки.
func Redirect(r *web.Request, back string) *web.Response {
	res := social.RedirectWith(r, social.Google, social.Options{
		Params: url.Values{"prompt": {"select_account"}},
	})
	if errors.Is(res.Cause(), social.ErrNotConfigured) {
		return fail(r, back, models.GoogleNotConfigured)
	}

	return res
}

// errGoogle — відмова з кодом для фронтенду.
type errGoogle models.GoogleAuthError

func (e errGoogle) Error() string { return string(e) }

func Show(r *web.Request) *web.Response {
	intent, linking := r.Session().Pull[linkIntent](linkKey)
	linking = linking && date.Now(r).Before(intent.Until)
	current := models.CurrentUser(r)
	back := "login"
	if linking {
		back = "profile"
	}

	// Вхід, початий гостем, не має підмінити сесію, у яку вже увійшли в іншій вкладці.
	if !linking && current != nil {
		return accounts.Home(r)
	}

	profile, err := social.User(r, social.Google)
	switch {
	case errors.Is(err, social.ErrDenied):
		return fail(r, back, models.GoogleDenied)
	case errors.Is(err, social.ErrInvalidState):
		return fail(r, back, models.GoogleState)
	case errors.Is(err, social.ErrNotConfigured):
		return fail(r, back, models.GoogleNotConfigured)
	case err != nil:
		// Збій Google чи мережі: людина може спробувати ще раз, причина — у журналі.
		return fail(r, back, models.GoogleFailed)
	}

	if linking {
		return link(r, current, intent.UserID, profile)
	}

	user, err := findOrCreateUser(r, profile)
	if code, ok := errors.AsType[errGoogle](err); ok {
		return fail(r, back, models.GoogleAuthError(code))
	}
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsActive {
		return fail(r, back, models.AccountInactive)
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return accounts.Home(r)
}

// fail повертає на вхід (або в профіль після привʼязки) з кодом помилки.
func fail(r *web.Request, back string, code models.GoogleAuthError) *web.Response {
	inertia.Flash(r, "google_error", string(code))

	return web.RedirectRoute(back)
}

func link(r *web.Request, current *models.User, userID int64, profile *social.Profile) *web.Response {
	if current == nil || current.ID != userID {
		return fail(r, "login", models.GoogleState)
	}
	if !current.IsActive {
		return fail(r, "login", models.AccountInactive)
	}

	owner, err := accountOwner(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case owner == current.ID:
		inertia.Flash(r, "toast", "Google привʼязано. Тепер можна входити й через нього.")
		return web.RedirectRoute("profile")
	case owner != 0:
		return fail(r, "profile", models.GoogleTaken)
	}

	account := newAccount(current.ID, profile)
	if err := model.Create(r, &account); err != nil {
		if db.IsUniqueViolation(err) {
			return fail(r, "profile", models.GoogleAlreadyLinked)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Google привʼязано. Тепер можна входити й через нього.")

	return web.RedirectRoute("profile")
}

func accountOwner(ctx context.Context, profile *social.Profile) (int64, error) {
	account, err := model.Query[models.SocialAccount]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if db.IsNotFound(err) {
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
	var user models.User

	err := db.Transaction(ctx, func(ctx context.Context) error {
		ownerID, err := accountOwner(ctx, profile)
		if err != nil {
			return err
		}
		if ownerID != 0 {
			user, err = signInLinked(ctx, ownerID, profile)
			return err
		}

		// Привʼязка за поштою — лише за підтвердженою Google-ом адресою.
		email := strings.ToLower(profile.VerifiedEmail())
		if email == "" {
			return errGoogle(models.GoogleEmailUnverified)
		}

		user, err = model.Query[models.User]().WhereEq("email", email).LockForUpdate().First(ctx)
		switch {
		case db.IsNotFound(err):
			now := date.Now(ctx)
			user = models.User{Name: cmp.Or(profile.Name, strings.SplitN(email, "@", 2)[0]), Email: email, EmailVerifiedAt: &now}
			if profile.Avatar != "" {
				user.AvatarURL = &profile.Avatar
			}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
		case err != nil:
			return err
		case !user.IsActive:
			// Вимкнений акаунт нічого не отримує: ні привʼязки, ні стертого пароля.
			return errGoogle(models.AccountInactive)
		default:
			linked, err := model.Query[models.SocialAccount]().
				WhereEq("user_id", user.ID).
				WhereEq("provider", profile.Provider).
				Exists(ctx)
			if err != nil {
				return err
			}
			if linked {
				return errGoogle(models.GoogleAlreadyLinked)
			}
			values := db.Values{}
			if user.EmailVerifiedAt == nil {
				// Хтось міг зареєструватися з чужою поштою й своїм паролем: такий пароль
				// прибираємо. Зміна пароля виводить і всі сесії «сквотера».
				values["password"] = nil
				values["email_verified_at"] = date.Now(ctx)
			}
			if user.AvatarURL == nil && profile.Avatar != "" {
				values["avatar_url"] = profile.Avatar
			}
			if len(values) > 0 {
				if err := model.Update(ctx, &user, values); err != nil {
					return err
				}
			}
		}

		account := newAccount(user.ID, profile)
		return model.Create(ctx, &account)
	})
	if db.IsUniqueViolation(err) {
		// Два одночасні повернення: друге бачить рядок першого.
		return nil, errGoogle(models.GoogleFailed)
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// signInLinked — вхід за вже привʼязаним Google. Дані акаунта Google оновлюються.
// Якщо пошта користувача ще не підтверджена, Google має підтвердити саме її.
func signInLinked(ctx context.Context, userID int64, profile *social.Profile) (models.User, error) {
	user, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return user, err
	}
	if !user.IsActive {
		return user, errGoogle(models.AccountInactive)
	}

	account := newAccount(userID, profile)
	if _, err := model.Query[models.SocialAccount]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		Update(ctx, db.Values{"email": account.Email, "avatar_url": account.AvatarURL}); err != nil {
		return user, err
	}

	if user.EmailVerifiedAt == nil {
		if !strings.EqualFold(profile.VerifiedEmail(), user.Email) {
			return user, errGoogle(models.GoogleEmailUnverified)
		}
		if err := model.Update(ctx, &user, db.Values{"email_verified_at": date.Now(ctx)}); err != nil {
			return user, err
		}
	}

	return user, nil
}
