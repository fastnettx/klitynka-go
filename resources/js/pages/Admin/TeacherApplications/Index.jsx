import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { ReviewActions, STATUS_TONES } from './partials/ReviewActions';

/**
 * Заявки викладачів (`/admin/teacher-applications`). Без фільтра сервер показує
 * заявки на розгляді; «Усі» — це `status=all` в адресі. Підтвердити чи відхилити
 * можна прямо зі списку або з картки заявки.
 */
export default function Index({ filters = {}, items, sort, statuses = [] }) {
    const columns = [
        {
            key: 'user',
            label: 'Заявник',
            primary: true,
            render: (application) => (
                <>
                    {application.user?.name}
                    <span className="data-table-sub">{application.user?.email}</span>
                </>
            ),
        },
        {
            key: 'subjects',
            label: 'Предмети',
            render: (application) => (
                <span className="admin-badges">
                    {(application.subjects ?? []).map((subject) => (
                        <Badge key={subject.value}>{subject.label}</Badge>
                    ))}
                </span>
            ),
        },
        {
            key: 'status',
            label: 'Статус',
            render: (application) => (
                <Badge dot tone={STATUS_TONES[application.status]}>
                    {application.status_label ?? application.status}
                </Badge>
            ),
        },
        { key: 'registered_via', label: 'Реєстрація' },
        {
            key: 'created_at',
            label: 'Подано',
            sortable: true,
            render: (application) => formatDateTime(application.created_at),
        },
    ];

    return (
        <AdminLayout title="Заявки викладачів">
            <PageHeader eyebrow="Адмінка" title="Заявки викладачів" />

            <DataTable
                actions={(application) => (
                    <>
                        <Button icon="eye" size="sm" to={`/admin/teacher-applications/${application.id}`}>
                            Переглянути
                        </Button>
                        <ReviewActions application={application} size="sm" />
                    </>
                )}
                columns={columns}
                empty={{ title: 'Заявок немає', text: 'Нові заявки на роль викладача зʼявляться тут.' }}
                filterControls={[
                    { name: 'status', label: 'Статус', allLabel: 'Усі', allValue: 'all', options: statuses },
                ]}
                filters={filters}
                label="Заявки викладачів"
                paginator={items}
                rows={items?.data ?? []}
                search="Пошук за імʼям або поштою"
                sort={sort}
            />
        </AdminLayout>
    );
}
