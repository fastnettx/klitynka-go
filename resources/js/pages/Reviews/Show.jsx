import { router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { formatNumber } from '@/constants/problems';
import { useComments } from '@/hooks/useComments';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { boardColumns, loadBoardOrder, nextToReview } from '@/utils/boardOrdering';
import { parsePoints } from '@/utils/reviewTotals';
import { filtersFromUrl, filtersQuery } from './partials/queueFilters';
import { ReviewView } from './partials/ReviewView';
import '@/pages/Submissions/Submissions.css';
import './Reviews.css';

function marksFrom(submission) {
    return Object.fromEntries(
        submission.problems.map((problem) => [
            problem.problem_id,
            {
                points:
                    problem.answer.teacher_points === null || problem.answer.teacher_points === undefined
                        ? ''
                        : formatNumber(problem.answer.teacher_points),
                note: problem.answer.teacher_note ?? '',
            },
        ]),
    );
}

/**
 * У порядку задач на екрані: сервер повертає помилки як `problems.{index}`,
 * і екран показує їх під задачею з тим самим номером.
 */
function payloadFrom(problems, marks) {
    return problems.map(({ problem_id: problemId }) => {
        const mark = marks[problemId];

        return {
            problem_id: problemId,
            teacher_points: parsePoints(mark.points),
            teacher_note: mark.note.trim() === '' ? null : mark.note.trim(),
        };
    });
}

/** Поля, під якими екран показує помилку; решта йде в загальне повідомлення. */
const SHOWN_ERROR = /^(submission|problems\.\d+\.teacher_points)$/;

/** `errors` Inertia (`{ ключ: 'англійський текст' }`) → `{ ключ: ['український'] }`, невидимі — у `submission`. */
function visibleErrors(serverErrors) {
    const errors = Object.fromEntries(
        Object.entries(serverErrors ?? {})
            .filter(([, message]) => typeof message === 'string' && message !== '')
            .map(([key, message]) => [key, [translateMessage(message) ?? FALLBACK_MESSAGE]]),
    );
    const unshown = Object.entries(errors)
        .filter(([key]) => !SHOWN_ERROR.test(key))
        .flatMap(([, messages]) => messages);

    if (Object.keys(errors).length === 0) {
        return { submission: [FALLBACK_MESSAGE] };
    }

    return unshown.length > 0 ? { ...errors, submission: [...(errors.submission ?? []), ...unshown] } : errors;
}

/**
 * Бали й нотатки живуть тут, поки викладач їх змінює. Монтується заново для
 * кожної здачі й після оцінювання (новий `key`) — тоді поля беруть збережене сервером.
 */
function Reviewer({ backTo, comments, commentsClosed, nextTo, submission }) {
    const [marks, setMarks] = useState(() => marksFrom(submission));
    const [errors, setErrors] = useState({});
    const [isBusy, setIsBusy] = useState(false);
    const [confirmReturn, setConfirmReturn] = useState(false);

    const changeMark = (problemId, change) =>
        setMarks((current) => ({ ...current, [problemId]: { ...current[problemId], ...change } }));

    // Оцінити й повернути — форми Inertia: сервер зберігає, ставить повідомлення
    // й повертає ту саму сторінку з уже збереженою здачею та свіжою чергою.
    const send = (method, url) =>
        new Promise((resolve, reject) => {
            setErrors({});
            router[method](
                url,
                { problems: payloadFrom(submission.problems, marks) },
                {
                    preserveScroll: true,
                    preserveState: true,
                    onStart: () => setIsBusy(true),
                    onSuccess: () => resolve(),
                    onError: (serverErrors) => {
                        const shown = visibleErrors(serverErrors);

                        setErrors(shown);
                        reject(new Error(Object.values(shown)[0][0]));
                    },
                    onFinish: () => {
                        setIsBusy(false);
                        resolve();
                    },
                },
            );
        });

    const grade = () => send('put', `/submissions/${submission.id}/grade`).catch(() => {});

    const returnWork = () => send('post', `/submissions/${submission.id}/return`).then(() => setConfirmReturn(false));

    return (
        <>
            <ReviewView
                backTo={backTo}
                comments={comments}
                commentsClosed={commentsClosed}
                errors={errors}
                isBusy={isBusy}
                marks={marks}
                nextTo={nextTo}
                onChangeMark={changeMark}
                onGrade={grade}
                onReturn={() => setConfirmReturn(true)}
                submission={submission}
            />

            {confirmReturn && (
                <ConfirmDialog
                    confirmLabel="Повернути на доопрацювання"
                    onCancel={() => setConfirmReturn(false)}
                    onConfirm={returnWork}
                    title="Повернути на доопрацювання?"
                    tone="primary"
                >
                    <p>
                        {submission.student.name} отримає нову спробу з копією своїх відповідей і фото та побачить ваші
                        бали, нотатки й коментарі. Дедлайн на повернену роботу не діє.
                    </p>
                    {submission.answers_seen && (
                        <Alert>
                            Учень уже бачить правильні відповіді до цього завдання — у новій спробі він зможе їх просто
                            переписати.
                        </Alert>
                    )}
                    <p className="field-hint">
                        Спроба {submission.attempt + 1} з {submission.assignment.attempts_limit}.
                    </p>
                </ConfirmDialog>
            )}
        </>
    );
}

/**
 * Екран перевірки здачі (`/review/{id}`). Фільтри черги з адреси йдуть далі —
 * у «Наступну здачу» й «До черги». «Наступна» рахується з `queue` (черга курсу
 * з тими самими фільтрами) і власного порядку карток викладача.
 */
export default function Show({ can = {}, comments = [], openReview = false, queue = [], submission }) {
    const page = usePage();
    const userId = page.props.auth?.user?.id;
    const courseId = submission.assignment.course.id;
    const query = filtersQuery(filtersFromUrl(page.url));
    const thread = useComments(submission.id, comments);

    const nextTo = useMemo(() => {
        const next = nextToReview(boardColumns(queue, loadBoardOrder(userId, courseId)), submission.id);

        return next ? `/review/${next.id}${query}` : null;
    }, [courseId, query, queue, submission.id, userId]);

    // Перевіряльник відкритого курсу (G17) прийшов зі спільної черги: черги курсу він не бачить.
    const backTo = openReview
        ? { label: 'До черги відкритих курсів', query: '', to: '/open-reviews' }
        : { label: 'До черги', query, to: `/courses/${courseId}/review${query}` };
    // Архівний курс лише для читання — і бали, і розмова (сервер однаково відмовить).
    const commentsClosed =
        can.comment === undefined ? submission.assignment.course.status === 'archived' : !can.comment;

    return (
        <AppLayout title={`Перевірка · ${submission.student.name}`}>
            <Reviewer
                backTo={backTo}
                comments={thread}
                commentsClosed={commentsClosed}
                key={`${submission.id}:${submission.status}:${submission.graded_at}`}
                nextTo={nextTo}
                submission={submission}
            />
        </AppLayout>
    );
}
