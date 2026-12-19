// Package users — користувачі в адмінці (UserResource): список, створення, зміна, видалення.
package users

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions/admin"
	userActions "app/actions/users"
	"app/handlers/admin/panel"
	"app/models"
)

const perPage = 20

// Index — список із пошуком, фільтрами (роль, пошта підтверджена, активний) і сортуванням.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewUsers()); err != nil {
		return web.Fail(err)
	}

	sort := panel.ParseSort(r, admin.UserSortColumns, panel.Sort{Column: "created_at", Direction: "desc"})
	search := panel.Search(r)
	filter := admin.UserFilter{Verified: panel.Ternary(r, "verified"), Active: panel.Ternary(r, "active")}
	var roleFilter *string
	if role := access.Role(r.URL.Query().Get("role")); slices.Contains(access.Roles, role) {
		filter.Role = &role
		roleFilter = new(string(role))
	}

	page, err := admin.Users(r, admin.List{Search: search, Column: sort.Column, Desc: sort.Desc()}, filter, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Users/Index", inertia.Props{
		"items": page.WithQueryString(),
		"filters": inertia.Props{
			"search":   panel.Nullable(search),
			"role":     roleFilter,
			"verified": filter.Verified,
			"active":   filter.Active,
		},
		"sort":  sort,
		"roles": admin.RoleOptions(),
	}, map[string]bool{
		"create":   viewer.CanCreateUser(),
		"edit":     viewer.CanEditUser(),
		"activate": viewer.CanActivateUser(),
		"delete":   viewer.CanDeleteUser(),
	})
}

// Create — порожня форма.
func Create(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanCreateUser()); err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Users/Form", inertia.Props{
		"user":  nil,
		"roles": admin.RoleOptions(),
	}, map[string]bool{
		"profile": true,
		"roles":   viewer.CanUpdateUserRoles(),
	})
}

// emailIsFree — пошта зберігається в нижньому регістрі, тож `Olena@` — та сама адреса:
// помилка форми з українським текстом, а не 500 від унікального індексу.
type emailIsFree struct {
	except int64
}

func (rule emailIsFree) Validate(ctx context.Context, field validation.Field) error {
	query := model.Query[models.User]().WhereEq("email", field.String())
	if rule.except != 0 {
		query = query.WhereNe("id", rule.except)
	}
	taken, err := query.Exists(ctx)
	if err != nil {
		return err
	}
	if taken {
		return field.Fail(userActions.EmailTaken)
	}

	return nil
}

// roleRules — кожна роль — одна з access.Roles.
func roleRules(roles *[]access.Role) validation.FieldRules {
	return rule.Field(roles, rule.Each(rule.Distinct, rule.In(access.Roles...)))
}

// StoreForm — CreateUser: пароль обовʼязковий, дата підтвердження — за замовчуванням зараз.
type StoreForm struct {
	Name            string        `json:"name"`
	Email           string        `json:"email" transform:"lowercase"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at"`
	Password        string        `json:"password"`
	Roles           []access.Role `json:"roles"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), emailIsFree{}),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(255)),
		roleRules(&f.Roles),
	)
}

// Store — новий акаунт; ролі — лише з правом users.roles.update.
func Store(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanCreateUser()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	verifiedAt := date.Now(r)
	if form.EmailVerifiedAt != nil {
		verifiedAt = form.EmailVerifiedAt.UTC()
	}
	user, err := userActions.CreateByAdmin(r, userActions.NewUser{
		Name:       form.Name,
		Email:      form.Email,
		Password:   form.Password,
		VerifiedAt: verifiedAt,
		Roles:      form.Roles,
		SetRoles:   viewer.CanUpdateUserRoles(),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Створено")

	return web.Redirect(editPath(user.ID))
}

func editPath(id int64) string {
	return fmt.Sprintf("/admin/users/%d/edit", id)
}

// Edit — форма користувача: профіль (users.update) і ролі (users.roles.update).
func Edit(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanEditUser()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := admin.EditUser(r, &user, viewer.UserID)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Users/Form", inertia.Props{
		"user":  form,
		"roles": admin.RoleOptions(),
	}, map[string]bool{
		"profile":  viewer.CanUpdateUserProfile(),
		"roles":    viewer.CanUpdateUserRoles(),
		"delete":   viewer.CanDeleteUser(),
		"activate": viewer.CanActivateUser(),
	})
}

// UpdateForm — EditUser. Поля профілю перевіряються лише з правом users.update (інакше
// їх не змінити, як вимкнені поля Filament); порожній пароль лишає старий.
// email_verified_at не надіслали — дата лишається; null — підтвердження знято.
type UpdateForm struct {
	Name            string                           `json:"name"`
	Email           string                           `json:"email" transform:"lowercase"`
	EmailVerifiedAt validation.Sometimes[*time.Time] `json:"email_verified_at"`
	Password        *string                          `json:"password"`
	Roles           []access.Role                    `json:"roles"`
}

func (f *UpdateForm) Rules(r *web.Request) (validation.Rules, error) {
	viewer := panel.Viewer(r)
	rules := []validation.FieldRules{roleRules(&f.Roles)}
	if viewer.CanUpdateUserProfile() {
		user, err := model.FromRoute[models.User](r, "user")
		if err != nil {
			return validation.Rules{}, err
		}
		rules = append(rules,
			rule.Field(&f.Name, rule.Required, rule.Max(255)),
			rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), emailIsFree{except: user.ID}),
			rule.Field(&f.Password, rule.Min(8), rule.Max(255)),
		)
	}

	return validation.For(f, rules...), nil
}

// Update — збереження форми. Свої ролі змінити не можна; новий пароль виводить людину
// з усіх пристроїв, а адмін, що змінив свій, лишається в поточній сесії.
func Update(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanEditUser()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	var changes userActions.UserChanges
	if viewer.CanUpdateUserProfile() {
		verifiedAt, sent := form.EmailVerifiedAt.Get()
		if verifiedAt != nil {
			verifiedAt = new(verifiedAt.UTC())
		}
		changes.Profile = &userActions.ProfileChanges{
			Name:           form.Name,
			Email:          form.Email,
			VerifiedAt:     verifiedAt,
			VerifiedAtSent: sent,
			Password:       form.Password,
		}
	}
	if viewer.CanUpdateUserRoles() && user.ID != viewer.UserID {
		changes.Roles = form.Roles
		if changes.Roles == nil {
			changes.Roles = []access.Role{}
		}
	}

	ownPassword, err := userActions.UpdateByAdmin(r, user.ID, viewer.UserID, changes)
	if err != nil {
		return web.Fail(err)
	}
	if ownPassword != nil {
		if err := auth.UpdatePassword(r, *ownPassword); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Збережено")

	return web.Back()
}

// deleteErrors — DELETE_ERRORS з EditUser: правила дії англійською, адмінка — українською.
var deleteErrors = map[string]string{
	userActions.CannotDeleteSelf:     "Свій акаунт видалити не можна.",
	userActions.TeachesActiveCourses: "Цей користувач викладає в активних курсах. Перенесіть їх в архів або вимкніть акаунт.",
	userActions.OwnsIssuedProblems:   "Задачі цього користувача є у виданих завданнях. Замість видалення вимкніть акаунт.",
}

// Destroy — видалення за правилами DeleteUserService; відмова — сповіщенням.
func Destroy(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanDeleteUser()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := userActions.DeleteByAdmin(r, user.ID, viewer.UserID); err != nil {
		if message, ok := panel.RuleBroken(err); ok {
			if text, known := deleteErrors[message]; known {
				message = text
			}
			return panel.Refuse(r, "Користувача не видалено. "+message)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Видалено")

	return web.Redirect("/admin/users")
}
