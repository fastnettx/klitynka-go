import { Link } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { formatNumber } from '@/utils/grading';
import { plural } from '@/utils/plural';
import { NmtLayout } from './partials/NmtLayout';

/** Найкращий результат: бал 100–200, а де шкали немає — тестові бали. */
function bestText(test) {
    if (test.best_scaled !== null) {
        return `Найкращий бал: ${test.best_scaled} зі 200`;
    }

    return `Найкращий результат: ${formatNumber(test.best_score)} з ${test.points}`;
}

function TestList({ tests }) {
    return (
        <ul className="nmt-list">
            {tests.map((test) => (
                <li key={test.id}>
                    <Link className="nmt-card" href={`/nmt/tests/${test.id}`}>
                        <span className="nmt-card-title">{test.title}</span>
                        {test.topic_name && <span className="nmt-muted">Тема: {test.topic_name}</span>}
                        <span className="nmt-muted">
                            {plural(test.problems, 'задача', 'задачі', 'задач')} ·{' '}
                            {plural(test.duration_minutes, 'хвилина', 'хвилини', 'хвилин')}
                        </span>
                        {(test.best_score !== null || test.open_attempt_id) && (
                            <span className="nmt-card-state">
                                {test.open_attempt_id && <Badge tone="warning">Не завершено</Badge>}
                                {test.best_score !== null && (
                                    <>
                                        <Badge tone="success">Пройдено</Badge>
                                        <span>{bestText(test)}</span>
                                    </>
                                )}
                            </span>
                        )}
                    </Link>
                </li>
            ))}
        </ul>
    );
}

/** Підготовка до НМТ (`/nmt`): опубліковані тести за роками — повні й за темами. */
export default function Index({ calculator, can, tests }) {
    const years = [...new Set(tests.map((test) => test.year))];

    return (
        <NmtLayout>
            <div className="nmt-page">
                <PageHeader
                    actions={
                        (calculator || can?.history) && (
                            <>
                                {can?.history && <Button to="/nmt/history">Мої спроби</Button>}
                                {calculator && <Button to="/nmt/calculator">Калькулятор бала</Button>}
                            </>
                        )
                    }
                    description="Повні тести у форматі іспиту й короткі за темами. Відповіді перевіряються одразу після завершення."
                    title="Підготовка до НМТ з математики"
                />

                {tests.length === 0 && (
                    <EmptyState title="Тестів ще немає">Ми готуємо їх — зазирніть трохи згодом.</EmptyState>
                )}

                {years.map((year) => {
                    const full = tests.filter((test) => test.year === year && test.kind === 'full');
                    const topic = tests.filter((test) => test.year === year && test.kind === 'topic');

                    return (
                        <section aria-labelledby={`nmt-${year}`} className="nmt-year" key={year}>
                            <h2 id={`nmt-${year}`}>{year} рік</h2>
                            {full.length > 0 && (
                                <>
                                    <h3>Повні тести</h3>
                                    <TestList tests={full} />
                                </>
                            )}
                            {topic.length > 0 && (
                                <>
                                    <h3>За темами</h3>
                                    <TestList tests={topic} />
                                </>
                            )}
                        </section>
                    );
                })}
            </div>
        </NmtLayout>
    );
}
