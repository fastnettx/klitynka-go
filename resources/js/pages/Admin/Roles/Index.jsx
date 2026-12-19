import { Badge } from '@/components/Badge/Badge';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';

/**
 * Ролі (`/admin/roles`) — лише перегляд: набір ролей і їхніх прав задає сидер, і
 * правка тут могла б тихо зламати модель доступу. Роль людини змінюється в «Користувачах».
 */
export default function Index({ items = [] }) {
    const columns = [
        {
            key: 'name',
            label: 'Роль',
            primary: true,
            render: (role) => (
                <>
                    {role.label ?? role.name}
                    <span className="data-table-sub">{role.name}</span>
                </>
            ),
        },
        { key: 'users_count', label: 'Користувачі', render: (role) => role.users_count ?? 0 },
        {
            key: 'permissions',
            label: 'Права',
            render: (role) =>
                role.permissions?.length ? (
                    <span className="admin-badges">
                        {role.permissions.map((permission) => (
                            <Badge key={permission}>{permission}</Badge>
                        ))}
                    </span>
                ) : (
                    <span className="admin-muted">Лише права в курсах</span>
                ),
        },
    ];

    return (
        <AdminLayout title="Ролі">
            <PageHeader eyebrow="Доступ" title="Ролі" />
            <DataTable columns={columns} label="Ролі" rowKey="name" rows={items} search={false} />
        </AdminLayout>
    );
}
