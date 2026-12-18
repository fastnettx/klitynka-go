import { Link } from '@inertiajs/react';
import { lazy, Suspense } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { Card } from '@/components/Card/Card';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { Skeleton } from '@/components/Skeleton/Skeleton';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { formatDayMonth } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import './StudentProgress.css';

const ProgressChart = lazy(() => import('./ProgressChart'));

const LEVEL_BADGES = {
    strong: { label: 'сильна тема', tone: 'success' },
    weak: { label: 'варто підтягнути', tone: 'danger' },
};

function Stat({ children, label }) {
    return (
        <Card as="section" className="progress-stat">
            <h3 className="progress-stat-label">{label}</h3>
            <div className="progress-stat-value">{children}</div>
        </Card>
    );
}

function OnTime({ onTime }) {
    const total = onTime.handed_in + onTime.missed;

    if (onTime.percent === null) {
        return <span className="progress-muted">Ще нічого не здано</span>;
    }

    return (
        <>
            <strong className="progress-number">{onTime.percent}%</strong>
            <span className="progress-muted">
                вчасно {onTime.on_time} з {total}
                {onTime.missed > 0 && ` · ${plural(onTime.missed, 'пропущене', 'пропущені', 'пропущених')}`}
            </span>
        </>
    );
}

function chartSummary(timeline) {
    return `Графік оцінок за порядком перевірки: ${timeline.map((point) => point.grade_12).join(', ')}.`;
}

/**
 * Прогрес учня в курсі — і для самого учня, і для викладача. `linkFor(cell)`
 * дає посилання на роботу (учню — здача, викладачу — екран перевірки).
 */
export function StudentProgress({ linkFor, progress }) {
    const { assignments, average, on_time: onTime, timeline, topics } = progress;

    return (
        <div className="student-progress">
            <div className="progress-stats">
                <Stat label="Середня оцінка">
                    {average ? (
                        <GradeBadge
                            grade={average.grade_12}
                            maxScore={average.max_score}
                            percent={average.percent}
                            score={average.score}
                        />
                    ) : (
                        <span className="progress-muted">Ще немає оцінок</span>
                    )}
                </Stat>
                <Stat label="Вчасність">
                    <OnTime onTime={onTime} />
                </Stat>
            </div>

            <Card as="section" className="progress-section">
                <h3 className="progress-heading">Оцінки</h3>
                {timeline.length === 0 ? (
                    <p className="progress-muted">Графік зʼявиться після першої оцінки.</p>
                ) : (
                    <figure aria-label={chartSummary(timeline)} className="progress-figure" role="img">
                        <Suspense fallback={<Skeleton height="100%" />}>
                            <ProgressChart timeline={timeline} />
                        </Suspense>
                    </figure>
                )}
            </Card>

            <Card as="section" className="progress-section">
                <h3 className="progress-heading">Теми</h3>
                {topics.length === 0 ? (
                    <p className="progress-muted">Теми зʼявляться, коли буде оцінене хоча б одне завдання з теми.</p>
                ) : (
                    <ul className="progress-topics">
                        {topics.map((item) => (
                            <li key={item.topic?.id ?? 'none'}>
                                <span className="progress-topic-title">{item.topic?.title ?? 'Без теми'}</span>
                                {item.level && LEVEL_BADGES[item.level] && (
                                    <Badge tone={LEVEL_BADGES[item.level].tone}>{LEVEL_BADGES[item.level].label}</Badge>
                                )}
                                <GradeBadge
                                    grade={item.summary.grade_12}
                                    maxScore={item.summary.max_score}
                                    percent={item.summary.percent}
                                    score={item.summary.score}
                                />
                            </li>
                        ))}
                    </ul>
                )}
            </Card>

            <Card as="section" className="progress-section">
                <h3 className="progress-heading">Завдання</h3>
                {assignments.length === 0 ? (
                    <p className="progress-muted">Завдань ще не видавали.</p>
                ) : (
                    <ul className="progress-assignments">
                        {assignments.map(({ assignment, cell }) => {
                            const href = linkFor(cell);

                            return (
                                <li key={assignment.id}>
                                    <span className="progress-assignment-title">
                                        {href ? <Link href={href}>{assignment.title}</Link> : assignment.title}
                                        <span className="progress-muted">
                                            {assignment.topic?.title ?? 'Без теми'}
                                            {assignment.due_at && ` · до ${formatDayMonth(assignment.due_at)}`}
                                        </span>
                                    </span>
                                    <span className="progress-assignment-result">
                                        <StatusPill late={cell.is_late} status={cell.status} />
                                        {cell.score !== null && cell.score !== undefined && (
                                            <GradeBadge
                                                compact
                                                grade={cell.grade_12}
                                                maxScore={cell.max_score}
                                                percent={cell.percent}
                                                score={cell.score}
                                            />
                                        )}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </Card>
        </div>
    );
}
