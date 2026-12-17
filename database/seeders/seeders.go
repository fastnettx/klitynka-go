package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/access"
)

// `laravel db:seed` запускає все по черзі; `laravel db:seed demo` — лише демо.
var All = []laravel.Seeder{
	{Name: "permissions", Run: permissions, WithoutEvents: true},
	{Name: "demo", Run: demo, WithoutEvents: true},
}

// permissions — ролі й права з access.RolePermissions (PHP PermissionSeeder).
func permissions(ctx context.Context) error {
	return access.Seed(ctx)
}
