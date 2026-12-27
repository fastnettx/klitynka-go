import { Badge } from '@/components/Badge/Badge';
import { Card } from '@/components/Card/Card';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { ReviewActions, STATUS_TONES } from './partials/ReviewActions';

function Detail({ children, label, wide = false }) {
    return (
        <div className={wide ? 'is-wide' : undefined}>
            <dt>{label}</dt>
            <dd>{children || children === 0 ? children : '—'}</dd>
        </div>
    );
}

/** Картка заявки викладача: заявник, анкета й рішення; кнопки розгляду — поки заявка на розгляді. */
export default function Show({ application }) {
    return (
        <AdminLayout title="Заявка викладача">
            <PageHeader
                actions={application.can_review && <ReviewActions application={application} />}
                back={{ label: 'Заявки викладачів', to: '/admin/teacher-applications' }}
                eyebrow="Заявки викладачів"
                title={application.user?.name ?? 'Заявка викладача'}
            />

            <Card as="section" className="admin-section">
                <h2>Заявник</h2>
                <dl className="admin-details">
                    <Detail label="Імʼя">{application.user?.name}</Detail>
                    <Detail label="Пошта">{application.user?.email}</Detail>
                    <Detail label="Реєстрація">{application.registered_via}</Detail>
                </dl>
            </Card>

            <Card as="section" className="admin-section">
                <h2>Анкета</h2>
                <dl className="admin-details">
                    <Detail label="Предмети" wide>
                        {application.subjects?.length > 0 && (
                            <span className="admin-badges">
                                {application.subjects.map((subject) => (
                                    <Badge key={subject.value}>{subject.label}</Badge>
                                ))}
                            </span>
                        )}
                    </Detail>
                    <Detail label="Освіта" wide>
                        {application.education}
                    </Detail>
                    <Detail label="Досвід" wide>
                        {application.experience}
                    </Detail>
                    <Detail label="Диплом чи профіль" wide>
                        {application.profile_url && (
                            <a href={application.profile_url} rel="noopener noreferrer nofollow" target="_blank">
                                {application.profile_url}
                            </a>
                        )}
                    </Detail>
                    <Detail label="Відкриті курси">
                        {application.wants_open_reviews ? 'Готовий перевіряти роботи' : 'Не зголошувався'}
                    </Detail>
                    <Detail label="Звʼязок">{application.contact}</Detail>
                    <Detail label="Подано">{formatDateTime(application.created_at)}</Detail>
                </dl>
            </Card>

            <Card as="section" className="admin-section">
                <h2>Рішення</h2>
                <dl className="admin-details">
                    <Detail label="Статус">
                        <Badge dot tone={STATUS_TONES[application.status]}>
                            {application.status_label ?? application.status}
                        </Badge>
                    </Detail>
                    <Detail label="Розглянув">{application.reviewer?.name}</Detail>
                    <Detail label="Коли">{formatDateTime(application.reviewed_at)}</Detail>
                    <Detail label="Причина відмови" wide>
                        {application.reject_reason}
                    </Detail>
                </dl>
            </Card>
        </AdminLayout>
    );
}
