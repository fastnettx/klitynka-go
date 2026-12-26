import { router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { MathText } from '@/components/MathText/MathText';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AnswerField } from '@/pages/Submissions/partials/AnswerField';
import '@/pages/Submissions/Submissions.css';
import { plural } from '@/utils/plural';
import { GuestSave, PuzzleLayout } from './partials/PuzzleLayout';
import { Stars, starsText } from './partials/Stars';
import './Puzzles.css';

/**
 * Відлік паузи після помилки. Сервер каже, скільки секунд лишилось (`seconds`), а
 * `key` змінюється з кожною новою паузою. Годинник пристрою може поспішати чи
 * відставати, тому рахуємо від моменту, коли прийшли дані, а не до абсолютного часу.
 */
function useCountdown(seconds, key) {
    const [left, setLeft] = useState(seconds);

    useEffect(() => {
        setLeft(seconds);

        if (!seconds) {
            return undefined;
        }

        const startedAt = performance.now();
        const timer = setInterval(() => {
            setLeft(Math.max(seconds - Math.floor((performance.now() - startedAt) / 1000), 0));
        }, 1000);

        return () => clearInterval(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [key]);

    return left;
}

const isEmpty = (value) =>
    value === null || value === undefined || value === '' || (Array.isArray(value) && value.length === 0);

function Result({ result }) {
    if (!result) {
        return null;
    }

    if (!result.correct) {
        return <Alert tone="info">Поки що неправильно. Перечитайте умову й спробуйте ще раз.</Alert>;
    }

    return (
        <Alert tone="success">
            <strong>Правильно!</strong>{' '}
            {result.stars > 0 ? `Ви отримали ${starsText(result.stars)}.` : 'Зірки за цю головоломку ви вже маєте.'}
            {result.badges?.length > 0 && (
                <span className="puzzle-result-line">
                    {result.badges.length === 1 ? 'Нова відзнака: ' : 'Нові відзнаки: '}
                    {result.badges.map((badge) => `«${badge.title}»`).join(', ')}.
                </span>
            )}
            {result.bonus_lesson && (
                <span className="puzzle-result-line">
                    Ви заробили безкоштовне заняття! Викладач уже знає — домовтеся з ним про час.
                </span>
            )}
        </Alert>
    );
}

/**
 * Головоломка: умова, поле відповіді й результат одразу. Після помилки — пауза й
 * підказка; після правильної відповіді — розвʼязок. Викладач лише переглядає.
 */
export default function Show({ can = {}, guest = false, next, puzzle, state }) {
    const { flash, props } = usePage();
    const signedIn = Boolean(props.auth?.user);
    const result = flash?.puzzle_result;
    const [value, setValue] = useState(null);
    const [errors, setErrors] = useState({});
    const [processing, setProcessing] = useState(false);
    const [hintOpen, setHintOpen] = useState(false);
    const wait = useCountdown(state.retry_in ?? 0, state.retry_at);
    const canAnswer = can.solve && !state.is_solved;

    const submit = (event) => {
        event.preventDefault();
        setErrors({});
        router.post(
            `/puzzles/${puzzle.id}/answers`,
            { value },
            {
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onFinish: () => setProcessing(false),
                onError: (failed) => setErrors(translateFormErrors(failed)),
            },
        );
    };

    return (
        <PuzzleLayout>
            <PageHeader
                back={{ label: 'Усі головоломки', to: '/puzzles' }}
                eyebrow="Цікаві задачі"
                title={puzzle.title}
            >
                <p className="puzzle-head-meta">
                    <Stars count={puzzle.difficulty} />
                    {state.is_solved && <Badge tone="success">Розвʼязано · {starsText(state.stars)}</Badge>}
                    {puzzle.is_archived && <Badge tone="neutral">В архіві</Badge>}
                    {state.attempts > 0 && (
                        <span className="puzzle-muted">{plural(state.attempts, 'спроба', 'спроби', 'спроб')}</span>
                    )}
                </p>
            </PageHeader>

            <div className="puzzle-page">
                <Card as="section">
                    <ProblemStatement figures={puzzle.figures} statement={puzzle.statement} />
                </Card>

                <div aria-live="polite" className="puzzle-live">
                    <Result result={result} />
                </div>

                {guest && state.is_solved && (
                    <GuestSave>
                        {starsText(state.stars)} за цю головоломку поки не збережено. Зареєструйтеся учнем — зірки
                        перейдуть в акаунт.
                    </GuestSave>
                )}

                {canAnswer && (
                    <Card as="form" className="puzzle-answer" onSubmit={submit}>
                        <AnswerField label="Ваша відповідь" onChange={setValue} problem={puzzle} value={value} />
                        {errors.value && <Alert tone="error">{errors.value}</Alert>}
                        <div className="puzzle-answer-actions">
                            <Button
                                disabled={wait > 0 || isEmpty(value)}
                                loading={processing}
                                type="submit"
                                variant="primary"
                            >
                                {wait > 0 ? `Наступна спроба через ${wait} с` : 'Перевірити'}
                            </Button>
                            {puzzle.hint && !hintOpen && (
                                <Button onClick={() => setHintOpen(true)} variant="ghost">
                                    Показати підказку
                                </Button>
                            )}
                        </div>
                        {state.attempts === 0 && (
                            <p className="field-hint">
                                Спроб без ліку. Після помилки — пауза пів хвилини, і зʼявиться підказка, якщо вона є.
                            </p>
                        )}
                    </Card>
                )}

                {puzzle.hint && (hintOpen || !canAnswer) && (
                    <Card as="section">
                        <h2>Підказка</h2>
                        <MathText>{puzzle.hint}</MathText>
                    </Card>
                )}

                {puzzle.solution && (
                    <Card as="section">
                        <h2>Розвʼязок</h2>
                        <MathText>{puzzle.solution}</MathText>
                    </Card>
                )}

                {!can.solve && !puzzle.is_archived && signedIn && (
                    <p className="field-hint">Ви лише переглядаєте головоломку: відповідають учні.</p>
                )}

                {(state.is_solved || !can.solve) && next && (
                    <div>
                        <Button
                            icon="arrowRight"
                            to={next.path ?? `/puzzles/${next.id}`}
                            variant={state.is_solved ? 'primary' : 'secondary'}
                        >
                            Наступна: {next.title}
                        </Button>
                    </div>
                )}
            </div>
        </PuzzleLayout>
    );
}
