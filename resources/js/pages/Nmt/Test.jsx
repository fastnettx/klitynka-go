import { useForm } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { TEST_KINDS } from '@/constants/nmt';
import { firstError } from '@/utils/inertiaVisit';
import { plural } from '@/utils/plural';
import { NmtLayout } from './partials/NmtLayout';

/** Опис тесту (`/nmt/tests/{id}`): скільки задач і часу, з таймером чи без, «Почати». */
export default function Test({ can, guest, test }) {
    const form = useForm({ with_timer: true });
    const error = firstError(form.errors);

    const start = (event) => {
        event.preventDefault();
        form.post(`/nmt/tests/${test.id}/attempts`);
    };

    return (
        <NmtLayout>
            <div className="nmt-page nmt-page--narrow">
                <PageHeader
                    back={{ label: 'Усі тести', to: '/nmt' }}
                    eyebrow={`${TEST_KINDS[test.kind]} · ${test.year}`}
                    title={test.title}
                />

                <Card as="section" aria-label="Про тест" className="nmt-about">
                    <dl className="nmt-facts">
                        <div>
                            <dt>Задач</dt>
                            <dd>{test.problems}</dd>
                        </div>
                        <div>
                            <dt>Час</dt>
                            <dd>{test.duration_minutes} хв</dd>
                        </div>
                        <div>
                            <dt>Найбільший бал</dt>
                            <dd>{test.points}</dd>
                        </div>
                    </dl>
                    {test.topic_name && <p>Тема: {test.topic_name}</p>}
                    {test.source && <p className="nmt-muted">Джерело: {test.source}</p>}

                    {error && <Alert tone="error">{error}</Alert>}

                    {!can.take && <Alert>Тести проходять учні. Вам доступний лише опис.</Alert>}

                    {can.take && test.open_attempt_id && (
                        <>
                            <p>Ви вже почали цей тест. Відповіді збережено — можна продовжити.</p>
                            <Button to={`/nmt/attempts/${test.open_attempt_id}`} variant="primary">
                                Продовжити тест
                            </Button>
                        </>
                    )}

                    {can.take && !test.open_attempt_id && (
                        <form className="nmt-start" onSubmit={start}>
                            <Checkbox
                                checked={form.data.with_timer}
                                hint={
                                    form.data.with_timer
                                        ? `Через ${plural(test.duration_minutes, 'хвилину', 'хвилини', 'хвилин')} тест завершиться сам. Таймер іде, навіть якщо закрити сторінку.`
                                        : 'Часу не обмежуємо: можна повернутися до тесту пізніше.'
                                }
                                label="З таймером, як на іспиті"
                                onChange={(event) => form.setData('with_timer', event.target.checked)}
                            />
                            <Button loading={form.processing} type="submit" variant="primary">
                                Почати тест
                            </Button>
                            {guest && (
                                <p className="nmt-muted">
                                    Реєстрація не потрібна. Щоб зберегти результат, зареєструйтеся після тесту.
                                </p>
                            )}
                        </form>
                    )}
                </Card>
            </div>
        </NmtLayout>
    );
}
