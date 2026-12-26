import { router } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { courseSubtitle } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { formatMoment } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import './OpenReviews.css';

function QueueItem({ busy, item, onClaim, onRelease }) {
    return (
        <Card as="article" className={`open-review${item.mine ? ' is-mine' : ''}`}>
            <div className="open-review-main">
                <p className="open-review-course">
                    {item.course} · {courseSubtitle({ subject: item.subject, grade_level: item.grade_level })}
                </p>
                <h3>{item.assignment}</h3>
                <p className="open-review-meta">
                    <span>Учень: {item.student}</span>
                    <span>здано {formatMoment(item.submitted_at)}</span>
                    {item.attempt > 1 && <span>спроба {item.attempt}</span>}
                    <span>чекає перевірки: {plural(item.unchecked_count, 'задача', 'задачі', 'задач')}</span>
                </p>
                {item.mine && (
                    <p className="open-review-claim">
                        <Badge tone="accent">Узято вами</Badge> закріплено до {formatMoment(item.claimed_until)}
                    </p>
                )}
            </div>
            <div className="open-review-actions">
                {item.mine ? (
                    <>
                        <Button to={`/review/${item.id}`} variant="primary">
                            Перевірити
                        </Button>
                        <Button disabled={busy} onClick={() => onRelease(item)}>
                            Повернути в чергу
                        </Button>
                    </>
                ) : (
                    <Button loading={busy} loadingText="Беремо…" onClick={() => onClaim(item)} variant="primary">
                        Узяти
                    </Button>
                )}
            </div>
        </Card>
    );
}

/**
 * Спільна черга відкритих курсів (`/open-reviews`): роботи, які перевіряє той, хто
 * їх узяв. Учня видно лише на імʼя.
 */
export default function Index({ items = [], maxClaims = 3, ttlHours = 48 }) {
    const [busyId, setBusyId] = useState(null);
    const [error, setError] = useState('');
    const mine = items.filter((item) => item.mine);
    const free = items.filter((item) => !item.mine);

    const send = (method, item) => {
        const url = `/open-reviews/${item.id}/claim`;
        const options = {
            preserveScroll: true,
            onStart: () => {
                setBusyId(item.id);
                setError('');
            },
            onFinish: () => setBusyId(null),
            onError: (errors) => {
                setError(Object.values(translateFormErrors(errors))[0] ?? 'Не вдалося. Спробуйте ще раз.');
                router.reload({ only: ['items'] });
            },
        };

        // У router.delete немає аргументу з даними: налаштування йдуть другим.
        return method === 'delete' ? router.delete(url, options) : router.post(url, {}, options);
    };

    return (
        <AppLayout title="Черга відкритих курсів">
            <PageHeader title="Черга відкритих курсів">
                Роботи учнів, які навчаються без оплати. Узята робота закріплена за вами на{' '}
                {plural(ttlHours, 'годину', 'години', 'годин')}, одночасно можна тримати до {maxClaims}.
            </PageHeader>

            {error && <Alert tone="error">{error}</Alert>}

            {items.length === 0 ? (
                <EmptyState title="Черга порожня">Усі роботи відкритих курсів перевірено. Дякуємо!</EmptyState>
            ) : (
                <div className="open-reviews">
                    {mine.length > 0 && (
                        <section aria-labelledby="open-reviews-mine">
                            <h2 id="open-reviews-mine">
                                Узяті вами: {mine.length} з {maxClaims}
                            </h2>
                            <ul className="open-review-list">
                                {mine.map((item) => (
                                    <li key={item.id}>
                                        <QueueItem
                                            busy={busyId === item.id}
                                            item={item}
                                            onRelease={(target) => send('delete', target)}
                                        />
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                    <section aria-labelledby="open-reviews-free">
                        <h2 id="open-reviews-free">Чекають перевірки: {free.length}</h2>
                        {free.length === 0 ? (
                            <p className="open-reviews-empty">Вільних робіт зараз немає.</p>
                        ) : (
                            <ul className="open-review-list">
                                {free.map((item) => (
                                    <li key={item.id}>
                                        <QueueItem
                                            busy={busyId === item.id}
                                            item={item}
                                            onClaim={(target) => send('post', target)}
                                        />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </div>
            )}
        </AppLayout>
    );
}
