import { router, useForm } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { DataTable } from '@/components/DataTable/DataTable';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { starsText } from '@/pages/Puzzles/partials/Stars';
import '@/pages/Puzzles/Puzzles.css';

const PENDING_OPTIONS = [{ value: '1', label: 'Лише ті, що чекають' }];

function ThresholdForm({ canManage, threshold }) {
    const form = useForm({ threshold: String(threshold) });
    const errors = translateFormErrors(form.errors);

    const submit = (event) => {
        event.preventDefault();
        form.transform((data) => ({ threshold: data.threshold === '' ? null : Number(data.threshold) }));
        form.put('/admin/bonus-lessons/threshold', { preserveScroll: true });
    };

    return (
        <Card as="form" className="admin-form-card" noValidate onSubmit={submit}>
            <h2>Поріг зірок</h2>
            <p className="field-hint">
                {threshold > 0
                    ? `Зараз учень отримує безкоштовне заняття за кожні ${starsText(threshold)}.`
                    : 'Зараз бонус вимкнено: заняття за зірки не видаються.'}{' '}
                Зміна порога не забирає вже зароблених занять. Якщо поріг знизити, учень отримає не більше одного
                заняття за наступну розвʼязану головоломку.
            </p>
            {canManage && (
                <div className="bonus-threshold">
                    <Input
                        error={errors.threshold}
                        hint="0 — вимкнути. Інакше від 5 до 10000."
                        inputMode="numeric"
                        label="Зірок на одне заняття"
                        max={10000}
                        min={0}
                        onChange={(event) => form.setData('threshold', event.target.value)}
                        type="number"
                        value={form.data.threshold}
                    />
                    <div>
                        <Button loading={form.processing} type="submit" variant="primary">
                            Зберегти поріг
                        </Button>
                    </div>
                </div>
            )}
        </Card>
    );
}

/**
 * Бонусні заняття (`/admin/bonus-lessons`): хто заробив безкоштовне заняття за зірки
 * головоломок і чи його вже проведено. Тут же — поріг зірок на одне заняття.
 */
export default function Index({ can: pageCan, filters = {}, items = [], threshold = 0 }) {
    const can = useAdminCan(pageCan);
    const redeem = (lesson) =>
        router.post(`/admin/bonus-lessons/${lesson.id}/redemption`, {}, { preserveScroll: true });

    const columns = [
        {
            key: 'student',
            label: 'Учень',
            primary: true,
            render: (lesson) => (
                <>
                    {lesson.student_name}
                    <span className="data-table-sub">{lesson.student_email}</span>
                </>
            ),
        },
        { key: 'stars_threshold', label: 'За скільки зірок', render: (lesson) => starsText(lesson.stars_threshold) },
        { key: 'earned_at', label: 'Зароблено', render: (lesson) => formatDateTime(lesson.earned_at) },
        {
            key: 'redeemed_at',
            label: 'Стан',
            render: (lesson) =>
                lesson.redeemed_at ? (
                    <Badge tone="neutral">Проведено {formatDateTime(lesson.redeemed_at)}</Badge>
                ) : (
                    <Badge dot tone="success">
                        Чекає
                    </Badge>
                ),
        },
    ];

    return (
        <AdminLayout title="Бонусні заняття">
            <PageHeader
                description="Безкоштовні заняття, які учні заробили зірками за головоломки. Викладач курсу теж бачить своїх учнів у рейтингу курсу."
                eyebrow="Адмінка"
                title="Бонусні заняття"
            />

            <ThresholdForm canManage={Boolean(can.manage)} threshold={threshold} />

            <DataTable
                actions={
                    can.manage
                        ? (lesson) =>
                              !lesson.redeemed_at && (
                                  <Button icon="check" onClick={() => redeem(lesson)} size="sm">
                                      Проведено
                                  </Button>
                              )
                        : undefined
                }
                columns={columns}
                empty={{
                    title: 'Занять поки немає',
                    text: 'Коли учень набере потрібну кількість зірок, заняття зʼявиться тут.',
                }}
                filterControls={[{ name: 'pending', label: 'Показати', options: PENDING_OPTIONS }]}
                filters={{ ...filters, pending: filters.pending ? '1' : '' }}
                label="Бонусні заняття"
                rows={items}
                search={false}
            />
        </AdminLayout>
    );
}
