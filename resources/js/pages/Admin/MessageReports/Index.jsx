import { Link, router } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import './MessageReports.css';

/**
 * Скарги на повідомлення (`/admin/message-reports`): шматок розмови навколо
 * оскарженого повідомлення. Розмови учнів адміністратор бачить лише тут.
 */
export default function Index({ can: pageCan, filters = {}, items = [] }) {
    const can = useAdminCan(pageCan);
    const resolve = (report) => router.put(`/admin/message-reports/${report.id}`, {}, { preserveScroll: true });

    return (
        <AdminLayout title="Скарги на повідомлення">
            <PageHeader
                actions={
                    <Button to={filters.pending ? '/admin/message-reports' : '/admin/message-reports?pending=1'}>
                        {filters.pending ? 'Показати всі' : 'Лише нерозглянуті'}
                    </Button>
                }
                description="Повідомлення з розмов учнів і викладачів, на які хтось поскаржився. Видно оскаржене повідомлення й кілька сусідніх."
                eyebrow="Адмінка"
                title="Скарги на повідомлення"
            />

            {items.length === 0 ? (
                <EmptyState title="Скарг немає">
                    Коли хтось поскаржиться на повідомлення, воно зʼявиться тут.
                </EmptyState>
            ) : (
                <ul className="report-list">
                    {items.map((report) => (
                        <li key={report.id}>
                            <Card>
                                <div className="report">
                                    <p className="report-head">
                                        <strong>{report.course_title}</strong>
                                        <span>учень: {report.student}</span>
                                        {report.resolved_at ? (
                                            <Badge tone="neutral">
                                                Розглянуто {formatDateTime(report.resolved_at)}
                                            </Badge>
                                        ) : (
                                            <Badge dot tone="warning">
                                                Чекає
                                            </Badge>
                                        )}
                                    </p>
                                    <p className="report-meta">
                                        Скаржиться {report.reporter}, {formatDateTime(report.created_at)}
                                        {report.reason ? `: «${report.reason}»` : ' — без пояснення'}
                                    </p>

                                    <ol className="report-context">
                                        {report.context.map((message) => (
                                            <li
                                                className={`report-message${message.reported ? ' is-reported' : ''}`}
                                                key={message.id}
                                            >
                                                <span className="report-message-meta">
                                                    {message.author ?? 'Видалений користувач'} ·{' '}
                                                    {formatDateTime(message.created_at)}
                                                    {message.removed_at && ' · автор видалив'}
                                                    {message.reported && ' · скарга на це повідомлення'}
                                                </span>
                                                <span className="report-message-body">
                                                    {message.body || '(лише фото)'}
                                                </span>
                                            </li>
                                        ))}
                                    </ol>

                                    <p className="report-actions">
                                        {can.editUser && report.author_id && (
                                            <Link href={`/admin/users/${report.author_id}/edit`}>
                                                Акаунт автора: {report.author}
                                            </Link>
                                        )}
                                        {can.review && !report.resolved_at && (
                                            <Button icon="check" onClick={() => resolve(report)} size="sm">
                                                Розглянуто
                                            </Button>
                                        )}
                                    </p>
                                </div>
                            </Card>
                        </li>
                    ))}
                </ul>
            )}
        </AdminLayout>
    );
}
