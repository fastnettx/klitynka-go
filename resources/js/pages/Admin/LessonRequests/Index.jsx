import { router } from '@inertiajs/react';
import { useState } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { visit } from '@/utils/inertiaVisit';
import { DASH, toneOf } from '../partials/cells';

/** Статуси заявки, якщо сервер не передав перелік (`models.LessonRequestStatuses`). */
const DEFAULT_STATUSES = [
    { value: 'new', label: 'Нова' },
    { value: 'contacted', label: 'Звʼязалися' },
    { value: 'closed', label: 'Закрита' },
];

const COMMENT_LIMIT = 40;

function truncate(text, limit) {
    return text.length > limit ? `${text.slice(0, limit).trimEnd()}…` : text;
}

/**
 * Заявки на пробне заняття з головної сторінки (`/admin/lesson-requests`). Адмін
 * звʼязується з людиною поза «Клітинкою» й позначає, що далі; закриту заявку
 * більше не змінюють. Дані заявки можна видалити — з підтвердженням.
 */
export default function Index({ can: pageCan, filters = {}, items, sort, statuses = DEFAULT_STATUSES }) {
    const can = useAdminCan(pageCan);
    const [toDelete, setToDelete] = useState(null);

    const setStatus = (request, status) =>
        router.put(`/admin/lesson-requests/${request.id}/status`, { status }, { preserveScroll: true });

    const columns = [
        {
            key: 'name',
            label: 'Імʼя',
            primary: true,
            render: (request) => (
                <>
                    {request.name}
                    <span className="data-table-sub">{request.contact}</span>
                </>
            ),
        },
        { key: 'subject', label: 'Предмет', render: (request) => request.subject?.label ?? DASH },
        { key: 'grade_level', label: 'Клас', render: (request) => request.grade_level ?? DASH },
        {
            key: 'comment',
            label: 'Коментар',
            render: (request) =>
                request.comment ? (
                    <span title={request.comment}>{truncate(request.comment, COMMENT_LIMIT)}</span>
                ) : (
                    DASH
                ),
        },
        {
            key: 'status',
            label: 'Статус',
            render: (request) => (
                <Badge dot tone={toneOf(request.status_color)}>
                    {request.status_label ?? request.status}
                </Badge>
            ),
        },
        {
            key: 'created_at',
            label: 'Надіслано',
            sortable: true,
            render: (request) => formatDateTime(request.created_at),
        },
    ];

    const actions = (request) => (
        <>
            {request.status !== 'contacted' && request.status !== 'closed' && (
                <Button onClick={() => setStatus(request, 'contacted')} size="sm">
                    Звʼязалися
                </Button>
            )}
            {request.status !== 'closed' && (
                <Button icon="check" onClick={() => setStatus(request, 'closed')} size="sm">
                    Закрити
                </Button>
            )}
            <Button icon="trash" onClick={() => setToDelete(request)} size="sm" variant="danger">
                Видалити
            </Button>
        </>
    );

    return (
        <AdminLayout title="Заявки на заняття">
            <PageHeader eyebrow="Адмінка" title="Заявки на заняття" />

            <DataTable
                actions={can.update ? actions : undefined}
                columns={columns}
                empty={{
                    title: 'Заявок поки немає',
                    text: 'Заявки на пробне заняття з головної сторінки зʼявляться тут.',
                }}
                filterControls={[{ name: 'status', label: 'Статус', options: statuses }]}
                filters={filters}
                label="Заявки на заняття"
                paginator={items}
                rows={items?.data ?? []}
                search="Пошук за імʼям або контактом"
                sort={sort}
            />

            {toDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setToDelete(null)}
                    onConfirm={async () => {
                        await visit('delete', `/admin/lesson-requests/${toDelete.id}`);
                        setToDelete(null);
                    }}
                    title="Видалити заявку?"
                >
                    Імʼя й контакт людини буде видалено назавжди.
                </ConfirmDialog>
            )}
        </AdminLayout>
    );
}
