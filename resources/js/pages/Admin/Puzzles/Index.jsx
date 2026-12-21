import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { Card } from '@/components/Card/Card';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { Stars } from '@/pages/Puzzles/partials/Stars';
import '@/pages/Puzzles/Puzzles.css';
import { DASH } from '../partials/cells';

const STATUS_TONES = { draft: 'neutral', published: 'success', archived: 'warning' };

const ANSWER_TYPE_LABELS = {
    number: 'Число',
    expression: 'Вираз',
    choice: 'Один варіант',
    multi_choice: 'Кілька варіантів',
};

/**
 * Головоломки розділу «Цікаві задачі» (`/admin/puzzles`). Учні бачать лише
 * опубліковані; статистика — скільки учнів пробували й скільки розвʼязали.
 */
export default function Index({ can: pageCan, enabled = true, filters = {}, items = [], statuses = [] }) {
    const can = useAdminCan(pageCan);
    const [switching, setSwitching] = useState(false);

    const setEnabled = (next) =>
        router.put(
            '/admin/puzzles/section',
            { enabled: next },
            {
                preserveScroll: true,
                onStart: () => setSwitching(true),
                onFinish: () => setSwitching(false),
            },
        );

    const columns = [
        {
            key: 'title',
            label: 'Назва',
            primary: true,
            wide: true,
            render: (puzzle) =>
                can.update ? <Link href={`/admin/puzzles/${puzzle.id}/edit`}>{puzzle.title}</Link> : puzzle.title,
        },
        { key: 'difficulty', label: 'Складність', render: (puzzle) => <Stars count={puzzle.difficulty} /> },
        {
            key: 'answer_type',
            label: 'Відповідь',
            render: (puzzle) => ANSWER_TYPE_LABELS[puzzle.answer_type] ?? puzzle.answer_type,
        },
        {
            key: 'status',
            label: 'Статус',
            render: (puzzle) => (
                <Badge dot tone={STATUS_TONES[puzzle.status] ?? 'neutral'}>
                    {puzzle.status_label}
                </Badge>
            ),
        },
        {
            key: 'solvers',
            label: 'Розвʼязали',
            render: (puzzle) => (puzzle.tried > 0 ? `${puzzle.solvers} з ${puzzle.tried}` : DASH),
        },
        { key: 'attempts', label: 'Спроб', render: (puzzle) => puzzle.attempts || DASH },
        {
            key: 'published_at',
            label: 'Опубліковано',
            render: (puzzle) => (puzzle.published_at ? formatDateTime(puzzle.published_at) : DASH),
        },
    ];

    return (
        <AdminLayout title="Головоломки">
            <PageHeader
                actions={
                    can.create && (
                        <Button icon="plus" to="/admin/puzzles/create" variant="primary">
                            Нова головоломка
                        </Button>
                    )
                }
                description="Розділ «Цікаві задачі»: учні розвʼязують їх поза завданнями й отримують зірки."
                eyebrow="Адмінка"
                title="Головоломки"
            />

            <Card className="puzzle-section-switch">
                <div>
                    <h2>
                        Розділ «Цікаві задачі»{' '}
                        <Badge dot tone={enabled ? 'success' : 'neutral'}>
                            {enabled ? 'Увімкнено' : 'Вимкнено'}
                        </Badge>
                    </h2>
                    <p>
                        {enabled
                            ? 'Учні й викладачі бачать розділ у меню, розвʼязують головоломки й дивляться рейтинг курсу.'
                            : 'Учні й викладачі не бачать розділу, учні — ще й рейтингу. Головоломки, зірки й зароблені заняття збережено; викладач і далі відмічає заняття проведеними в рейтингу курсу.'}
                    </p>
                </div>
                {can.update && (
                    <Button
                        loading={switching}
                        onClick={() => setEnabled(!enabled)}
                        variant={enabled ? 'secondary' : 'primary'}
                    >
                        {enabled ? 'Вимкнути розділ' : 'Увімкнути розділ'}
                    </Button>
                )}
            </Card>

            <DataTable
                actions={
                    can.update
                        ? (puzzle) => (
                              <Button icon="pencil" size="sm" to={`/admin/puzzles/${puzzle.id}/edit`}>
                                  Змінити
                              </Button>
                          )
                        : undefined
                }
                columns={columns}
                empty={{ title: 'Головоломок поки немає', text: 'Створіть першу — учні побачать її після публікації.' }}
                filterControls={[{ name: 'status', label: 'Статус', options: statuses }]}
                filters={filters}
                label="Головоломки"
                rows={items}
                search="Пошук за назвою або умовою"
            />
        </AdminLayout>
    );
}
