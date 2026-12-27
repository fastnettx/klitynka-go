import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Icon } from '@/components/Icon/Icon';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { useLinksRefresh } from '@/hooks/useLinksRefresh';
import { AnswerField } from '@/pages/Submissions/partials/AnswerField';
import { IMMEDIATE_TYPES, isAnswered, unansweredNumbers } from '@/pages/Submissions/partials/answerState';
import { SaveIndicator } from '@/pages/Submissions/partials/SaveIndicator';
import { useAutosave } from '@/pages/Submissions/partials/useAutosave';
import { visit } from '@/utils/inertiaVisit';
import { jsonRequest } from '@/utils/jsonRequest';
import { plural } from '@/utils/plural';
import { formatLeft, WARNING_SECONDS } from './partials/countdown';
import { NmtLayout } from './partials/NmtLayout';
import { useCountdown } from './partials/useCountdown';
import { useFreshAttempt } from './partials/useFreshAttempt';
import '@/pages/Submissions/Submissions.css';

/** Малюнки перечитуємо окремо: набрані відповіді й таймер лишаються як є. */
const REFRESHED = ['figures'];

const FINISH_FAILED =
    'Не вдалося завершити тест. Перевірте звʼязок і спробуйте ще раз — збережені відповіді не зникнуть.';

/** Номери задач: де ми зараз і де вже є відповідь. */
function Navigator({ current, onSelect, problems, values }) {
    return (
        <nav aria-label="Задачі тесту">
            <ol className="nmt-navigator">
                {problems.map((problem, index) => {
                    const answered = isAnswered(problem, values[problem.problem_id]);

                    return (
                        <li key={problem.problem_id}>
                            <button
                                aria-current={index === current ? 'step' : undefined}
                                aria-label={`Задача ${index + 1}, ${answered ? 'є відповідь' : 'без відповіді'}`}
                                className={`nmt-navigator-item${answered ? ' is-answered' : ''}`}
                                onClick={() => onSelect(index)}
                                type="button"
                            >
                                {index + 1}
                                {answered && <Icon name="check" size={12} />}
                            </button>
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}

function Timer({ left }) {
    const isWarning = left <= WARNING_SECONDS;

    return (
        <p
            aria-label={`Лишилося часу: ${formatLeft(left)}`}
            className={`nmt-timer${isWarning ? ' is-warning' : ''}`}
            role="timer"
        >
            <Icon name="clock" size={18} />
            {formatLeft(left)}
        </p>
    );
}

function Workspace({ attempt, figures }) {
    const { problems, test } = attempt;
    const [values, setValues] = useState(() =>
        Object.fromEntries(problems.map((problem) => [problem.problem_id, problem.value])),
    );
    const [current, setCurrent] = useState(0);
    const [confirm, setConfirm] = useState(null);
    const [isFinishing, setIsFinishing] = useState(false);
    const [finishError, setFinishError] = useState('');
    const headingRef = useRef(null);
    const moved = useRef(false);
    const isMounted = useRef(false);

    useEffect(() => {
        isMounted.current = true;

        return () => {
            isMounted.current = false;
        };
    }, []);

    const autosave = useAutosave(async (problemId, value, { keepalive = false } = {}) => {
        try {
            await jsonRequest(`/nmt/attempts/${attempt.id}/answers/${problemId}`, {
                method: 'PUT',
                body: { value },
                keepalive,
            });
        } catch (error) {
            // Спробу вже закрито (час вийшов або завершено в іншій вкладці) — показуємо результат.
            if (error.errors?.attempt && isMounted.current) {
                router.reload();
            }

            throw error;
        }
    });

    const finish = async (data) => {
        await visit('post', `/nmt/attempts/${attempt.id}/finish`, data);
        // Вдале завершення вже показало сторінку результату; ми тут — отже, запит не дійшов.
        throw new Error(FINISH_FAILED);
    };

    const finishNow = async () => {
        setConfirm(null);
        setIsFinishing(true);
        setFinishError('');
        // Останнє набране — навіть якщо щось не збереглося, час однаково вийшов.
        await autosave.flush();

        try {
            await finish({ time_up: true });
        } catch (error) {
            setFinishError(error.message);
            setIsFinishing(false);
        }
    };

    const left = useCountdown(attempt.seconds_left, finishNow);
    const isOver = left === 0;

    // Після переходу фокус — на номері задачі: клавіатура й читач екрана починають з умови.
    useEffect(() => {
        if (moved.current) {
            headingRef.current?.focus();
        }
    }, [current]);

    const select = (index) => {
        moved.current = true;
        setCurrent(index);
    };

    const change = (problem, value) => {
        setValues((all) => ({ ...all, [problem.problem_id]: value }));
        autosave.change(problem.problem_id, value, IMMEDIATE_TYPES.includes(problem.answer_type) ? 0 : undefined);
    };

    const askToFinish = async () => {
        setFinishError('');
        setIsFinishing(true);
        const saved = await autosave.flush();
        setIsFinishing(false);

        if (!saved) {
            setFinishError('Не всі відповіді збережено. Перевірте звʼязок і спробуйте ще раз.');

            return;
        }

        setConfirm({ unanswered: unansweredNumbers(problems, values, {}) });
    };

    const problem = problems[current];
    const indicator = <SaveIndicator error={autosave.error} onRetry={autosave.retry} status={autosave.status} />;
    const answeredCount = problems.filter((item) => isAnswered(item, values[item.problem_id])).length;

    return (
        <div className="nmt-page nmt-attempt">
            <header className="nmt-attempt-header">
                <h1>{test.title}</h1>
                <p className="nmt-muted">
                    Відповіли на {answeredCount} з {problems.length}
                </p>
            </header>

            {left !== null && left <= WARNING_SECONDS && !isOver && (
                <Alert>Лишилося менше 5 хвилин. Коли час вийде, тест завершиться сам.</Alert>
            )}
            {isOver && <Alert>Час вийшов. Рахуємо результат…</Alert>}

            <Navigator current={current} onSelect={select} problems={problems} values={values} />

            <Card aria-labelledby="nmt-problem" as="article" className="nmt-problem" key={problem.problem_id}>
                <header className="nmt-problem-header">
                    <h2 id="nmt-problem" ref={headingRef} tabIndex={-1}>
                        Задача {current + 1}
                    </h2>
                    <span className="nmt-muted">{plural(problem.points, 'бал', 'бали', 'балів')}</span>
                </header>
                <ProblemStatement figures={figures[problem.problem_id]} statement={problem.statement} />
                <AnswerField
                    disabled={isOver}
                    number={current + 1}
                    onChange={(value) => change(problem, value)}
                    problem={problem}
                    value={values[problem.problem_id]}
                />
            </Card>

            {finishError && <Alert tone="error">{finishError}</Alert>}

            <div className="nmt-attempt-steps">
                <Button disabled={current === 0} onClick={() => select(current - 1)}>
                    Попередня
                </Button>
                <Button disabled={current === problems.length - 1} onClick={() => select(current + 1)}>
                    Наступна
                </Button>
                {autosave.status !== 'error' && indicator}
            </div>

            <footer className="nmt-attempt-footer">
                {left === null ? <p className="nmt-muted">Без таймера</p> : <Timer left={left} />}
                {/* Незбережене має бути видно завжди; решта станів — під задачею. */}
                {autosave.status === 'error' && indicator}
                <Button loading={isFinishing} onClick={isOver ? finishNow : askToFinish} variant="primary">
                    Завершити тест
                </Button>
            </footer>

            {confirm && (
                <ConfirmDialog
                    cancelLabel="Повернутися до тесту"
                    confirmLabel="Завершити тест"
                    onCancel={() => setConfirm(null)}
                    onConfirm={() => finish()}
                    title="Завершити тест?"
                    tone="primary"
                >
                    {confirm.unanswered.length > 0 ? (
                        <p>
                            Без відповіді: <strong>{confirm.unanswered.join(', ')}</strong>. За ці задачі буде 0 балів.
                        </p>
                    ) : (
                        <p>Відповіді є на всі задачі.</p>
                    )}
                    <p className="field-hint">Після завершення змінити відповіді не можна.</p>
                </ConfirmDialog>
            )}
        </div>
    );
}

/** Проходження тесту (`/nmt/attempts/{id}`): одна задача на екран, час рахує сервер. */
export default function Attempt({ attempt, figures }) {
    const { failed, isStale, refresh } = useFreshAttempt(attempt);

    useLinksRefresh(REFRESHED);

    return (
        <NmtLayout title={attempt.test.title}>
            {isStale ? (
                <Alert action={failed && <Button onClick={refresh}>Повторити</Button>} tone={failed ? 'error' : 'info'}>
                    {failed
                        ? 'Не вдалося завантажити ваші відповіді. Перевірте звʼязок.'
                        : 'Завантажуємо ваші відповіді…'}
                </Alert>
            ) : (
                <Workspace attempt={attempt} figures={figures ?? {}} key={attempt.loaded_at} />
            )}
        </NmtLayout>
    );
}
