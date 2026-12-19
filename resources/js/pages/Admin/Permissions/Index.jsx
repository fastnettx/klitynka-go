import { Badge } from '@/components/Badge/Badge';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';

/**
 * Глобальні права (`/admin/permissions`) — лише перегляд, як і ролі. Доступ до
 * курсів, здач і журналу дає не це, а роль людини в конкретному курсі.
 */
export default function Index({ filters = {}, items = [] }) {
    const columns = [
        { key: 'name', label: 'Право', primary: true, render: (permission) => permission.name },
        {
            key: 'roles',
            label: 'Ролі',
            render: (permission) =>
                permission.roles?.length ? (
                    <span className="admin-badges">
                        {permission.roles.map((role) => (
                            <Badge key={role.name} tone="accent">
                                {role.label ?? role.name}
                            </Badge>
                        ))}
                    </span>
                ) : (
                    '—'
                ),
        },
    ];

    return (
        <AdminLayout title="Права">
            <PageHeader eyebrow="Доступ" title="Права" />
            <DataTable
                columns={columns}
                empty={{ title: 'Прав поки немає' }}
                filters={filters}
                label="Права"
                rowKey="name"
                rows={items}
                search="Пошук за назвою"
            />
        </AdminLayout>
    );
}
