package admin

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/access"
	"app/models"
)

// UserFilter — фільтри списку користувачів; nil — без фільтра.
type UserFilter struct {
	Role     *access.Role
	Verified *bool
	Active   *bool
}

// UserRow — рядок списку користувачів.
type UserRow struct {
	ID            int64         `json:"id"`
	Name          string        `json:"name"`
	Email         string        `json:"email"`
	Roles         []access.Role `json:"roles"`
	EmailVerified bool          `json:"email_verified"`
	IsActive      bool          `json:"is_active"`
	CreatedAt     time.Time     `json:"created_at"`
}

// UserSortColumns — колонки, за якими сортує список (sortable у UserResource).
var UserSortColumns = []string{"name", "is_active", "created_at"}

// Users — UserResource::table: пошук за іменем і поштою, фільтри роль / пошта
// підтверджена / активний, найновіші першими.
func Users(ctx context.Context, list List, filter UserFilter, page pagination.Page) (*pagination.Paginator[UserRow], error) {
	query := model.Query[models.User]()
	if list.Search != "" {
		pattern := likePattern(list.Search)
		query = query.WhereRaw("(name ilike ? escape '!' or email ilike ? escape '!')", pattern, pattern)
	}
	if filter.Role != nil {
		query = query.WhereRaw(`exists (select 1 from user_roles ur join roles r on r.id = ur.role_id
			where ur.user_id = users.id and r.name = ?)`, string(*filter.Role))
	}
	if filter.Verified != nil {
		if *filter.Verified {
			query = query.WhereNotNull("email_verified_at")
		} else {
			query = query.WhereNull("email_verified_at")
		}
	}
	if filter.Active != nil {
		query = query.WhereEq("is_active", *filter.Active)
	}

	users, err := query.OrderByRaw(list.order(list.Column)).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	roles, err := RolesOfUsers(ctx, model.Keys(users.Items()))
	if err != nil {
		return nil, err
	}

	return users.Map[UserRow](func(user models.User) UserRow {
		return UserRow{
			ID:            user.ID,
			Name:          user.Name,
			Email:         user.Email,
			Roles:         orEmpty(roles[user.ID]),
			EmailVerified: user.EmailVerifiedAt != nil,
			IsActive:      user.IsActive,
			CreatedAt:     user.CreatedAt,
		}
	}), nil
}

// RolesOfUsers — ролі кожного користувача одним запитом, по порядку access.Roles.
func RolesOfUsers(ctx context.Context, userIDs []any) (map[int64][]access.Role, error) {
	out := map[int64][]access.Role{}
	if len(userIDs) == 0 {
		return out, nil
	}

	type row struct {
		UserID int64
		Name   string
	}
	rows, err := db.Select[row](ctx,
		`select ur.user_id, r.name from user_roles ur join roles r on r.id = ur.role_id where ur.user_id in (?)`,
		db.In(userIDs))
	if err != nil {
		return nil, err
	}

	names := map[int64]map[string]bool{}
	for _, r := range rows {
		if names[r.UserID] == nil {
			names[r.UserID] = map[string]bool{}
		}
		names[r.UserID][r.Name] = true
	}
	for userID, has := range names {
		for _, role := range access.Roles {
			if has[string(role)] {
				out[userID] = append(out[userID], role)
			}
		}
	}

	return out, nil
}

func orEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}

// RoleOptions — ролі для фільтра й форми, з назвами українською.
func RoleOptions() []Option {
	options := make([]Option, len(access.Roles))
	for i, role := range access.Roles {
		options[i] = Option{Value: role, Label: role.Label()}
	}

	return options
}

// UserForm — користувач у формі редагування.
type UserForm struct {
	ID              int64         `json:"id"`
	Name            string        `json:"name"`
	Email           string        `json:"email"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at"`
	Roles           []access.Role `json:"roles"`
	IsActive        bool          `json:"is_active"`
	IsSelf          bool          `json:"is_self"`
}

// EditUser — дані форми користувача.
func EditUser(ctx context.Context, user *models.User, viewerID int64) (UserForm, error) {
	roles, err := access.RolesOf(ctx, user.ID)
	if err != nil {
		return UserForm{}, err
	}

	return UserForm{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: user.EmailVerifiedAt,
		Roles:           orEmpty(roles),
		IsActive:        user.IsActive,
		IsSelf:          user.ID == viewerID,
	}, nil
}
