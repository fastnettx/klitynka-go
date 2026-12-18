package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// Привʼязки батьків — як ParentLinkPolicy у PHP. Код видає й батьків відвʼязує учень;
// код вводить і дітей зі свого кабінету прибирає акаунт батьків (розділ 11).
// Глобальних прав тут немає: доступ дає саме роль, а не адмінські права.

// ManageParents — учень: код для батьків і привʼязані батьки.
func ManageParents() auth.Ability[models.User] {
	return hasRole(access.Student)
}

// ManageChildren — батьки: привʼязати дитину кодом і прибрати її з кабінету.
func ManageChildren() auth.Ability[models.User] {
	return hasRole(access.Parent)
}

func hasRole(role access.Role) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		has, err := access.HasRole(ctx, user.ID, role)
		if err != nil {
			return err
		}

		return auth.Allow(has)
	}
}

// IsParentOf — `User::isParentOf`: доступ дає лише підтверджена привʼязка. Акаунт без
// ролі батьків не бачить дитини, навіть якщо привʼязка лишилась: інакше він читав би
// роботи, але не міг би сам відвʼязатися.
func IsParentOf(ctx context.Context, parentID, studentID int64) (bool, error) {
	linked, err := db.Table("parent_links").
		WhereEq("parent_id", parentID).
		WhereEq("student_id", studentID).
		WhereNotNull("confirmed_at").
		Exists(ctx)
	if err != nil || !linked {
		return false, err
	}

	return access.HasRole(ctx, parentID, access.Parent)
}
