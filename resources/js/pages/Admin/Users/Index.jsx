import { useState } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { visit } from '@/utils/inertiaVisit';
import { optionLabel, YES_NO_OPTIONS, YesNo } from '../partials/cells';
import { ActivationDialog } from './partials/ActivationDialog';

/**
 * Користувачі (`/admin/users`): пошук за імʼям і поштою, фільтри за роллю,
 * підтвердженням пошти й активністю. Змінити — на окремій сторінці; вимкнути
 * чи ввімкнути — тут, з підтвердженням. Масових дій немає: видалення йде лише
 * через сторінку користувача, де сервер перевіряє його правила.
 */
export default function Index({ can: pageCan, filters = {}, items, roles = [], sort }) {
    const can = useAdminCan(pageCan);
    const [toToggle, setToToggle] = useState(null);

    const columns = [
        {
            key: 'name',
            label: 'Імʼя',
            primary: true,
            sortable: true,
            render: (user) => user.name,
        },
        { key: 'email', label: 'Пошта', render: (user) => user.email },
        {
            key: 'roles',
            label: 'Ролі',
            render: (user) =>
                user.roles?.length ? (
                    <span className="admin-badges">
                        {user.roles.map((role) => (
                            <Badge key={role} tone="accent">
                                {optionLabel(roles, role)}
                            </Badge>
                        ))}
                    </span>
                ) : (
                    '—'
                ),
        },
        {
            key: 'email_verified',
            label: 'Пошта підтверджена',
            render: (user) => <YesNo value={user.email_verified} />,
        },
        { key: 'is_active', label: 'Активний', sortable: true, render: (user) => <YesNo value={user.is_active} /> },
        {
            key: 'created_at',
            label: 'Зареєстровано',
            sortable: true,
            render: (user) => formatDateTime(user.created_at),
        },
    ];

    const actions = (user) =>
        can.edit || can.activate ? (
            <>
                {can.edit && (
                    <Button icon="pencil" size="sm" to={`/admin/users/${user.id}/edit`}>
                        Змінити
                    </Button>
                )}
                {can.activate && (
                    <Button
                        onClick={() => setToToggle(user)}
                        size="sm"
                        variant={user.is_active ? 'danger' : 'secondary'}
                    >
                        {user.is_active ? 'Вимкнути' : 'Увімкнути'}
                    </Button>
                )}
            </>
        ) : null;

    return (
        <AdminLayout title="Користувачі">
            <PageHeader
                actions={
                    can.create && (
                        <Button icon="plus" to="/admin/users/create" variant="primary">
                            Створити користувача
                        </Button>
                    )
                }
                eyebrow="Адмінка"
                title="Користувачі"
            />

            <DataTable
                actions={can.edit || can.activate ? actions : undefined}
                columns={columns}
                empty={{ title: 'Користувачів поки немає' }}
                filterControls={[
                    { name: 'role', label: 'Роль', allLabel: 'Усі', options: roles },
                    { name: 'verified', label: 'Пошта підтверджена', options: YES_NO_OPTIONS },
                    { name: 'active', label: 'Активний', options: YES_NO_OPTIONS },
                ]}
                filters={filters}
                label="Користувачі"
                paginator={items}
                rows={items?.data ?? []}
                search="Пошук за імʼям або поштою"
                sort={sort}
            />

            {toToggle && (
                <ActivationDialog
                    onClose={() => setToToggle(null)}
                    onConfirm={() =>
                        visit('post', `/admin/users/${toToggle.id}/activation`, { is_active: !toToggle.is_active })
                    }
                    user={toToggle}
                />
            )}
        </AdminLayout>
    );
}
