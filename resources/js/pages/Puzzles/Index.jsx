import { Link, router } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { Icon } from '@/components/Icon/Icon';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { ProgressBar } from '@/components/ProgressBar/ProgressBar';
import { Select } from '@/components/Select/Select';
import { Tabs } from '@/components/Tabs/Tabs';
import { formatDayMonth } from '@/utils/formatDate';
import { GuestSave, PuzzleLayout } from './partials/PuzzleLayout';
import { Stars, starsText } from './partials/Stars';
import './Puzzles.css';

const SHOW_TABS = [
    { id: 'all', label: 'Усі' },
    { id: 'unsolved', label: 'Не розвʼязані' },
    { id: 'solved', label: 'Розвʼязані' },
];

const DIFFICULTIES = [
    { value: '', label: 'Будь-яка складність' },
    { value: '1', label: '★ — легкі' },
    { value: '2', label: '★★ — середні' },
    { value: '3', label: '★★★ — складні' },
];

/** Адреса списку з фільтрами; «усі» й «будь-яка складність» в адресу не пишемо. */
function listUrl({ show, difficulty }) {
    const params = new URLSearchParams();

    if (show && show !== 'all') {
        params.set('show', show);
    }

    if (difficulty) {
        params.set('difficulty', String(difficulty));
    }

    const query = params.toString();

    return query ? `/puzzles?${query}` : '/puzzles';
}

function BonusProgress({ bonus, stars }) {
    const waiting = bonus.lessons.filter((lesson) => !lesson.redeemed_at);

    return (
        <Card as="section" className="puzzle-bonus">
            <h2>Безкоштовне заняття</h2>
            {bonus.threshold > 0 ? (
                <>
                    <p>
                        За кожні {starsText(bonus.threshold)} — одне безкоштовне заняття з викладачем.{' '}
                        {bonus.remaining > 0
                            ? `До наступного лишилось ${starsText(bonus.remaining)}.`
                            : 'Наступне вже ваше — розвʼяжіть ще одну головоломку.'}
                    </p>
                    <ProgressBar
                        label={`${stars} з ${bonus.next_at}`}
                        max={bonus.threshold}
                        showValue={false}
                        value={bonus.threshold - bonus.remaining}
                    />
                </>
            ) : (
                <p>Зараз заняття за зірки не видаються.</p>
            )}

            {bonus.lessons.length > 0 && (
                <ul className="puzzle-bonus-list">
                    {bonus.lessons.map((lesson) => (
                        <li key={lesson.id}>
                            <span>
                                За {starsText(lesson.stars_threshold)} · {formatDayMonth(lesson.earned_at)}
                            </span>
                            {lesson.redeemed_at ? (
                                <Badge tone="neutral">Проведено</Badge>
                            ) : (
                                <Badge tone="success">Чекає на вас</Badge>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {waiting.length > 0 && (
                <p className="field-hint">Домовтеся з викладачем про час — він позначить заняття проведеним.</p>
            )}
        </Card>
    );
}

function BadgeShelf({ badges }) {
    const earned = badges.filter((badge) => badge.awarded_at).length;

    return (
        <Card as="section">
            <h2>
                Відзнаки <span className="puzzle-muted">{`${earned} з ${badges.length}`}</span>
            </h2>
            <ul className="puzzle-badges">
                {badges.map((badge) => (
                    <li className={badge.awarded_at ? 'is-earned' : undefined} key={badge.key}>
                        <Icon name={badge.awarded_at ? 'trophy' : 'star'} size={22} />
                        <span>
                            <strong>{badge.title}</strong>
                            <span className="puzzle-badge-text">{badge.description}</span>
                            <span className="puzzle-badge-state">
                                {badge.awarded_at ? `Отримано ${formatDayMonth(badge.awarded_at)}` : 'Ще попереду'}
                            </span>
                        </span>
                    </li>
                ))}
            </ul>
        </Card>
    );
}

/**
 * «Цікаві задачі»: головоломки платформи. Учень бачить свої зірки, відзнаки й шлях до
 * безкоштовного заняття; гість — зірки, зібрані в цьому браузері, й запрошення
 * зареєструватись; викладач і адміністратор — лише список для перегляду.
 */
export default function Index({ bonus, can = {}, courses = [], filters = {}, guest = false, puzzles = [], summary }) {
    const show = filters.show ?? 'all';
    const difficulty = filters.difficulty ?? '';
    const go = (next) => router.get(listUrl({ show, difficulty, ...next }), {}, { preserveScroll: true });

    return (
        <PuzzleLayout>
            <PageHeader
                description={
                    can.solve
                        ? 'Розвʼязуйте головоломки, збирайте зірки й відзнаки. Спроб без ліку.'
                        : 'Головоломки, які бачать учні. Розвʼязують їх лише учні.'
                }
                title="Цікаві задачі"
            />

            <div className="puzzles-page">
                {guest &&
                    (summary?.stars > 0 ? (
                        <GuestSave>
                            У вас {starsText(summary.stars)}, але вони не збережені: зникнуть, коли закриєте браузер.
                            Зареєструйтеся учнем — зірки перейдуть в акаунт, а з ними відзнаки й шлях до безкоштовного
                            заняття.
                        </GuestSave>
                    ) : (
                        <p className="puzzle-guest-note">
                            Розвʼязувати можна без реєстрації. Щоб зберегти зірки й отримувати відзнаки,{' '}
                            <Link href="/register">зареєструйтеся</Link> або <Link href="/login">увійдіть</Link>.
                        </p>
                    ))}

                {summary && (
                    <section aria-label="Ваші результати" className="puzzle-summary">
                        <Card className="puzzle-stat">
                            <Icon name="star" size={28} />
                            <strong>{summary.stars}</strong>
                            <span>{starsText(summary.stars).replace(/^\d+ /, '')}</span>
                        </Card>
                        <Card className="puzzle-stat">
                            <Icon name="check" size={28} />
                            <strong>{summary.solved}</strong>
                            <span>розвʼязано</span>
                        </Card>
                    </section>
                )}

                {courses.length > 0 && (
                    <nav aria-label="Рейтинги курсів" className="puzzle-course-links">
                        {courses.map((course) => (
                            <Button icon="trophy" key={course.id} to={`/courses/${course.id}/leaderboard`}>
                                Рейтинг: {course.title}
                            </Button>
                        ))}
                    </nav>
                )}

                <div className="puzzle-filters">
                    {can.solve && (
                        <Tabs
                            label="Які головоломки показати"
                            onChange={(id) => go({ show: id })}
                            tabs={SHOW_TABS}
                            value={show}
                        />
                    )}
                    <Select
                        hideLabel
                        label="Складність"
                        onChange={(event) => go({ difficulty: event.target.value })}
                        options={DIFFICULTIES}
                        value={String(difficulty)}
                    />
                </div>

                {puzzles.length === 0 ? (
                    <EmptyState title={show === 'all' && !difficulty ? 'Головоломок поки немає' : 'Тут порожньо'}>
                        {show === 'all' && !difficulty
                            ? 'Нові головоломки зʼявляться тут — зазирніть пізніше.'
                            : 'За цими фільтрами нічого немає. Спробуйте інші.'}
                    </EmptyState>
                ) : (
                    <ul className="puzzle-list">
                        {puzzles.map((puzzle) => (
                            <li key={puzzle.id}>
                                <Link className="puzzle-card" href={puzzle.path ?? `/puzzles/${puzzle.id}`}>
                                    <span className="puzzle-card-title">{puzzle.title}</span>
                                    <span className="puzzle-card-meta">
                                        <Stars count={puzzle.difficulty} />
                                        {puzzle.is_solved && (
                                            <Badge tone="success">
                                                <Icon name="check" size={14} /> Розвʼязано
                                            </Badge>
                                        )}
                                        {puzzle.is_archived && <Badge tone="neutral">В архіві</Badge>}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}

                {summary && bonus && (
                    <div className="puzzle-extras">
                        <BonusProgress bonus={bonus} stars={summary.stars} />
                        <BadgeShelf badges={summary.badges} />
                    </div>
                )}
            </div>
        </PuzzleLayout>
    );
}
