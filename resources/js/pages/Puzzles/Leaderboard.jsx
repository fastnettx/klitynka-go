import { Head, router, usePage } from '@inertiajs/react';
import { Avatar } from '@/components/Avatar/Avatar';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDayMonth } from '@/utils/formatDate';
import { starsText } from './partials/Stars';
import './Puzzles.css';

function BonusLessons({ lessons }) {
    const redeem = (lesson) => router.post(`/bonus-lessons/${lesson.id}/redemption`, {}, { preserveScroll: true });

    return (
        <Card as="section">
            <h2>Безкоштовні заняття учнів</h2>
            {lessons.length === 0 ? (
                <p className="puzzle-muted">Поки ніхто з учнів курсу не заробив заняття.</p>
            ) : (
                <ul className="puzzle-bonus-list">
                    {lessons.map((lesson) => (
                        <li key={lesson.id}>
                            <span>
                                <strong>{lesson.student_name}</strong>
                                <span className="puzzle-badge-text">
                                    За {starsText(lesson.stars_threshold)} · зароблено{' '}
                                    {formatDayMonth(lesson.earned_at)}
                                </span>
                            </span>
                            {lesson.redeemed_at ? (
                                <Badge tone="neutral">Проведено {formatDayMonth(lesson.redeemed_at)}</Badge>
                            ) : (
                                <Button icon="check" onClick={() => redeem(lesson)} size="sm">
                                    Проведено
                                </Button>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

/**
 * Рейтинг курсу за зірками головоломок. Зірки спільні на всю платформу, рейтинг —
 * серед учнів одного курсу. Викладач бачить ще й зароблені учнями заняття.
 */
export default function Leaderboard({ bonus_lessons: bonusLessons, can = {}, course, courses = [], me, rows = [] }) {
    const puzzlesEnabled = usePage().props.puzzles_enabled !== false;

    return (
        <AppLayout title="Рейтинг курсу">
            <Head title={`Рейтинг · ${course.title}`} />
            <PageHeader
                back={{ label: 'До курсу', to: `/courses/${course.id}` }}
                description="Зірки за головоломки. Однакова кількість зірок — те саме місце."
                eyebrow={course.title}
                title="Рейтинг курсу"
            />

            <div className="puzzle-page">
                {courses.length > 1 && (
                    <Select
                        label="Курс"
                        onChange={(event) => router.get(`/courses/${event.target.value}/leaderboard`)}
                        options={courses.map((item) => ({ value: String(item.id), label: item.title }))}
                        value={String(course.id)}
                    />
                )}

                {rows.length === 0 ? (
                    <EmptyState title="У курсі ще немає учнів">Рейтинг зʼявиться, коли учні приєднаються.</EmptyState>
                ) : (
                    <Card as="section" padding="sm">
                        <ol className="leaderboard">
                            {rows.map((row) => (
                                <li className={row.user_id === me ? 'is-me' : undefined} key={row.user_id}>
                                    <span className="leaderboard-rank">
                                        <span className="visually-hidden">Місце </span>
                                        {row.rank}
                                    </span>
                                    <Avatar name={row.name} size="sm" src={row.avatar_url} />
                                    <span className="leaderboard-name">
                                        {row.name}
                                        {row.user_id === me && <span className="puzzle-muted"> — це ви</span>}
                                    </span>
                                    <span className="leaderboard-score">
                                        <strong>{starsText(row.stars)}</strong>
                                        <span className="puzzle-muted">розвʼязано {row.solved}</span>
                                    </span>
                                </li>
                            ))}
                        </ol>
                    </Card>
                )}

                {can.redeem && bonusLessons && <BonusLessons lessons={bonusLessons} />}

                {puzzlesEnabled && (
                    <div>
                        <Button icon="star" to="/puzzles">
                            До головоломок
                        </Button>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
