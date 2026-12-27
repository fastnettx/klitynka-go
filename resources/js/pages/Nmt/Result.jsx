import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { formatDateTime } from '@/utils/formatDate';
import { formatNumber } from '@/utils/grading';
import { plural } from '@/utils/plural';
import { NmtLayout } from './partials/NmtLayout';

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

/** Результат завершеної спроби — за тією самою адресою, що й проходження. */
export default function Result({ guest, result }) {
    const { test } = result;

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
                    {result.is_available && (
                        <Button to={`/nmt/tests/${test.id}`} variant={guest ? 'secondary' : 'primary'}>
                            Пройти ще раз
                        </Button>
                    )}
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
            </div>
        </NmtLayout>
    );
}
