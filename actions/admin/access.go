package admin

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/access"
)

// RoleRow — роль із кількістю людей і правами (RoleResource).
type RoleRow struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	UsersCount  int      `json:"users_count"`
	Permissions []string `json:"permissions"`
}

// Roles — ролі за назвою; права ролі — за назвою.
func Roles(ctx context.Context) ([]RoleRow, error) {
	type roleRow struct {
		ID         int64
		Name       string
		UsersCount int
	}
	roles, err := db.Select[roleRow](ctx,
		`select r.id, r.name, (select count(*) from user_roles ur where ur.role_id = r.id) as users_count
		 from roles r order by r.name`)
	if err != nil {
		return nil, err
	}

	links, err := rolePermissionLinks(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]RoleRow, len(roles))
	for i, role := range roles {
		permissions := []string{}
		for _, link := range links {
			if link.Role == role.Name {
				permissions = append(permissions, link.Permission)
			}
		}
		rows[i] = RoleRow{
			Name:        role.Name,
			Label:       access.Role(role.Name).Label(),
			UsersCount:  role.UsersCount,
			Permissions: permissions,
		}
	}

	return rows, nil
}

// PermissionRow — право й ролі, що його мають (PermissionResource).
type PermissionRow struct {
	Name  string           `json:"name"`
	Roles []PermissionRole `json:"roles"`
}

// PermissionRole — роль у рядку права, як у контракті: `{name, label}`.
type PermissionRole struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// Permissions — права за назвою; search — частина назви.
func Permissions(ctx context.Context, search string) ([]PermissionRow, error) {
	names, err := db.Table("permissions").OrderBy("name").Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}
	links, err := rolePermissionLinks(ctx)
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(search)
	rows := []PermissionRow{}
	for _, name := range names {
		if needle != "" && !strings.Contains(strings.ToLower(name), needle) {
			continue
		}
		roles := []PermissionRole{}
		for _, link := range links {
			if link.Permission == name {
				roles = append(roles, PermissionRole{Name: link.Role, Label: access.Role(link.Role).Label()})
			}
		}
		rows = append(rows, PermissionRow{Name: name, Roles: roles})
	}

	return rows, nil
}

type rolePermission struct {
	Role       string
	Permission string
}

func rolePermissionLinks(ctx context.Context) ([]rolePermission, error) {
	links, err := db.Select[rolePermission](ctx,
		`select r.name as role, p.name as permission from role_permissions rp
		 join roles r on r.id = rp.role_id join permissions p on p.id = rp.permission_id
		 order by p.name, r.name`)

	return links, err
}
