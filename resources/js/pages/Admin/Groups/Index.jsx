import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { DASH, YES_NO_OPTIONS, YesNo } from '../partials/cells';

/**
 * Групи всіх курсів (`/admin/groups`) — лише перегляд. Керує групами викладач у
 * застосунку: архівування переводить учнів, і це правило живе на сервері.
 */
export default function Index({ courses = [], filters = {}, items, sort }) {
    const columns = [
        { key: 'name', label: 'Група', primary: true, sortable: true, render: (group) => group.name },
        {
            key: 'course',
            label: 'Курс',
            sortable: true,
            render: (group) => group.course?.title ?? group.course_title ?? DASH,
        },
        { key: 'students_count', label: 'Учні', sortable: true, render: (group) => group.students_count ?? 0 },
        {
            key: 'is_archived',
            label: 'В архіві',
            sortable: true,
            render: (group) => <YesNo value={group.is_archived} />,
        },
        {
            key: 'created_at',
            label: 'Створено',
            sortable: true,
            render: (group) => formatDateTime(group.created_at),
        },
    ];

    return (
        <AdminLayout title="Групи">
            <PageHeader eyebrow="Адмінка" title="Групи" />

            <DataTable
                columns={columns}
                empty={{ title: 'Груп поки немає' }}
                filterControls={[
                    { name: 'archived', label: 'В архіві', options: YES_NO_OPTIONS },
                    { name: 'course', label: 'Курс', options: courses },
                ]}
                filters={filters}
                label="Групи"
                paginator={items}
                rows={items?.data ?? []}
                search="Пошук за групою або курсом"
                sort={sort}
            />
        </AdminLayout>
    );
}
