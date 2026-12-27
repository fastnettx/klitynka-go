import { Link } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { ProgressBar } from '@/components/ProgressBar/ProgressBar';
import { useLinksRefresh } from '@/hooks/useLinksRefresh';
import { formatDateTime } from '@/utils/formatDate';
import { formatNumber } from '@/utils/grading';
import { plural } from '@/utils/plural';
import { NmtLayout } from './partials/NmtLayout';
import { ResultProblems } from './partials/ResultProblems';
import '@/pages/Submissions/Submissions.css';

/** Посилання на малюнки підписані ненадовго — перечитуємо лише їх. */
const REFRESHED = ['figures'];

function Scaled({ result }) {
    if (result.scaled_score !== null) {
        return (
            <p className="nmt-result-main">
                <strong>{result.scaled_score}</strong> зі 200
            </p>
        );
    }

    return (
        <p>
            Поріг не подолано: бал за шкалою 100–200 дають, якщо набрати щонайменше{' '}
            {plural(result.pass_score, 'тестовий бал', 'тестові бали', 'тестових балів')}.
        </p>
    );
}

function Topics({ topics }) {
    return (
        <Card aria-labelledby="nmt-topics" as="section" className="nmt-scores">
            <h2 id="nmt-topics">Результат за темами</h2>
            {topics.map((topic) => (
                <ProgressBar
                    key={topic.id ?? 'none'}
                    label={`${topic.name ?? 'Без теми'}: ${formatNumber(topic.score)} з ${formatNumber(topic.max_score)}`}
                    max={topic.max_score}
                    value={topic.score}
                />
            ))}
        </Card>
    );
}

function Review({ topics }) {
    return (
        <Card aria-labelledby="nmt-review" as="section" className="nmt-about">
            <h2 id="nmt-review">Що повторити</h2>
            <ol className="nmt-review">
                {topics.map((topic) => (
                    <li key={topic.id}>
                        {topic.name}
                        {topic.test_id && (
                            <>
                                {' — '}
                                <Link href={`/nmt/tests/${topic.test_id}`}>пройти тест за темою</Link>
                            </>
                        )}
                    </li>
                ))}
            </ol>
        </Card>
    );
}

/** Результат завершеної спроби — за тією самою адресою, що й проходження. */
export default function Result({ can, figures, guest, result }) {
    const { test } = result;

    useLinksRefresh(REFRESHED);

    return (
        <NmtLayout title={`Результат — ${test.title}`}>
            <div className="nmt-page nmt-page--narrow">
                <PageHeader back={{ label: 'Усі тести', to: '/nmt' }} eyebrow="Результат" title={test.title} />

                <Card as="section" aria-label="Результат" className="nmt-about">
                    {result.pass_score !== null && <Scaled result={result} />}
                    <p className={result.pass_score === null ? 'nmt-result-main' : undefined}>
                        Тестових балів: <strong>{formatNumber(result.score)}</strong> з {formatNumber(result.max_score)}
                    </p>
                    <p className="nmt-muted">Завершено {formatDateTime(result.finished_at)}</p>
                    <div className="nmt-actions">
                        {result.is_available && (
                            <Button to={`/nmt/tests/${test.id}`} variant={guest ? 'secondary' : 'primary'}>
                                Пройти ще раз
                            </Button>
                        )}
                        {can?.history && <Button to="/nmt/history">Мої спроби</Button>}
                        {guest && <Button to="/#lesson-request">Записатися на пробне заняття</Button>}
                    </div>
                </Card>

                {guest && (
                    <Card as="section" aria-label="Зберегти результат" className="nmt-about">
                        <p>
                            Результат поки лише в цьому браузері. Зареєструйтеся або увійдіть учнем — і він збережеться
                            в акаунті.
                        </p>
                        <div className="nmt-actions">
                            <Button to="/register" variant="primary">
                                Зареєструватися
                            </Button>
                            <Button to="/login">Увійти</Button>
                        </div>
                    </Card>
                )}

                {result.topics.length > 1 && <Topics topics={result.topics} />}
                {result.review.length > 0 && <Review topics={result.review} />}
                <ResultProblems figures={figures ?? {}} problems={result.problems} />
            </div>
        </NmtLayout>
    );
}
