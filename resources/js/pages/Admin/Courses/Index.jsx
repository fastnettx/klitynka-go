import { useState } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { DASH } from '../partials/cells';
import { DeleteCourseDialog } from './partials/DeleteCourseDialog';
import { subjectLabel } from './partials/courseOptions';

/**
 * Курси всіх викладачів (`/admin/courses`). Створити й змінити — на окремій
 * сторінці; видалити можна лише курс в архіві (`can_delete` у рядку).
 */
export default function Index({ can: pageCan, filters = {}, items, sort, subjects }) {
    const can = useAdminCan(pageCan);
    const [toDelete, setToDelete] = useState(null);

    const columns = [
        { key: 'title', label: 'Назва', primary: true, sortable: true, render: (course) => course.title },
        {
            key: 'subject',
            label: 'Предмет',
            sortable: true,
            render: (course) => subjectLabel(course.subject, subjects),
        },
        { key: 'grade_level', label: 'Клас', sortable: true, render: (course) => course.grade_level ?? DASH },
        {
            key: 'teacher',
            label: 'Викладач',
            sortable: true,
            render: (course) => course.teacher?.name ?? course.teacher_name ?? DASH,
        },
        {
            key: 'status',
            label: 'Стан',
            sortable: true,
            render: (course) =>
                course.status === 'archived' ? <Badge>В архіві</Badge> : <Badge tone="success">Активний</Badge>,
        },
        { key: 'students_count', label: 'Учні', sortable: true, render: (course) => course.students_count ?? 0 },
        { key: 'topics_count', label: 'Теми', sortable: true, render: (course) => course.topics_count ?? 0 },
        {
            key: 'created_at',
            label: 'Створено',
            sortable: true,
            render: (course) => formatDateTime(course.created_at),
        },
    ];

    const canDeleteRow = (course) => Boolean(can.delete && (course.can_delete ?? course.status === 'archived'));

    const actions = (course) =>
        can.edit || canDeleteRow(course) ? (
            <>
                {can.edit && (
                    <Button icon="pencil" size="sm" to={`/admin/courses/${course.id}/edit`}>
                        Змінити
                    </Button>
                )}
                {canDeleteRow(course) && (
                    <Button icon="trash" onClick={() => setToDelete(course)} size="sm" variant="danger">
                        Видалити
                    </Button>
                )}
            </>
        ) : null;

    return (
        <AdminLayout title="Курси">
            <PageHeader
                actions={
                    can.create && (
                        <Button icon="plus" to="/admin/courses/create" variant="primary">
                            Створити курс
                        </Button>
                    )
                }
                eyebrow="Адмінка"
                title="Курси"
            />

            <DataTable
                actions={can.edit || can.delete ? actions : undefined}
                columns={columns}
                empty={{ title: 'Курсів поки немає' }}
                filters={filters}
                label="Курси"
                paginator={items}
                rows={items?.data ?? []}
                search="Пошук за назвою або викладачем"
                sort={sort}
            />

            {toDelete && <DeleteCourseDialog course={toDelete} onClose={() => setToDelete(null)} />}
        </AdminLayout>
    );
}
