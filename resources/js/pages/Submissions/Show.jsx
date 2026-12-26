import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { useComments } from '@/hooks/useComments';
import { AppLayout } from '@/layouts/AppLayout';
import { visit } from '@/utils/inertiaVisit';
import { deleteAnswerPhoto, saveAnswer, uploadAnswerPhoto } from './partials/answerRequests';
import { BACK_TO_CABINET } from './partials/answerState';
import { ResultView } from './partials/ResultView';
import { SolveView } from './partials/SolveView';
import { useAutosave } from './partials/useAutosave';
import './Submissions.css';

/** Вибір варіанта зберігається одразу; набір тексту — після паузи. */
const IMMEDIATE_TYPES = ['choice', 'multi_choice'];

/**
 * Посилання на фото й малюнки підписані на 15 хвилин. Здачу перечитуємо
 * раніше — і коли учень повертається на вкладку після довгої перерви.
 */
export const LINKS_REFRESH_MS = 10 * 60 * 1000;

function byProblem(problems, pick) {
    return Object.fromEntries(problems.map((problem) => [problem.problem_id, pick(problem)]));
}

/**
 * Робоче місце над здачею. Відповіді й фото беруться зі здачі один раз, а
 * далі живуть тут і зберігаються автоматично (JSON-запити, не візити Inertia).
 * Перечитана здача приносить лише свіжі посилання на фото — набране не губиться.
 */
function Workspace({ comments, submission }) {
    const [values, setValues] = useState(() => byProblem(submission.problems, (problem) => problem.answer.value));
    const [photos, setPhotos] = useState(() => byProblem(submission.problems, (problem) => problem.answer.photos));
    const [uploading, setUploading] = useState(0);
    const autosave = useAutosave((problemId, value, options) => saveAnswer(submission.id, problemId, value, options));

    const changeAnswer = (problem, value) => {
        setValues((current) => ({ ...current, [problem.problem_id]: value }));
        autosave.change(problem.problem_id, value, IMMEDIATE_TYPES.includes(problem.answer_type) ? 0 : undefined);
    };

    const uploadPhoto = async (problem, file) => {
        setUploading((count) => count + 1);

        try {
            const photo = await uploadAnswerPhoto(submission.id, problem.problem_id, file);
            setPhotos((current) => ({
                ...current,
                [problem.problem_id]: [...(current[problem.problem_id] ?? []), photo],
            }));
        } finally {
            setUploading((count) => count - 1);
        }
    };

    // Фото живуть у стані, а свіжі посилання приходять з перечитаною здачею.
    const freshUrls = new Map(
        submission.problems.flatMap((problem) => problem.answer.photos.map((photo) => [photo.id, photo.url])),
    );
    const photosWithFreshUrls = Object.fromEntries(
        Object.entries(photos).map(([problemId, list]) => [
            problemId,
            list.map((photo) => (freshUrls.has(photo.id) ? { ...photo, url: freshUrls.get(photo.id) } : photo)),
        ]),
    );

    const deletePhoto = async (problem, photo) => {
        await deleteAnswerPhoto(submission.id, problem.problem_id, photo.id);
        setPhotos((current) => ({
            ...current,
            [problem.problem_id]: (current[problem.problem_id] ?? []).filter((item) => item.id !== photo.id),
        }));
    };

    // Сервер оцінює, ставить повідомлення й повертає ту саму сторінку вже зі зданою роботою.
    const submit = () => visit('post', `/submissions/${submission.id}/submit`);

    return (
        <SolveView
            autosave={autosave}
            comments={comments}
            onChangeAnswer={changeAnswer}
            onDeletePhoto={deletePhoto}
            onSubmit={submit}
            onUploadPhoto={uploadPhoto}
            photos={photosWithFreshUrls}
            submission={submission}
            uploading={uploading > 0}
            values={values}
        />
    );
}

/** Перечитує здачу кожні 10 хвилин і коли вкладка знову видима після довгої перерви. */
function useLinksRefresh() {
    const lastLoad = useRef(0);

    useEffect(() => {
        lastLoad.current = Date.now();

        const refresh = () => {
            lastLoad.current = Date.now();
            router.reload({ only: ['submission'] });
        };
        const refreshIfStale = () => {
            if (document.visibilityState === 'visible' && Date.now() - lastLoad.current >= LINKS_REFRESH_MS) {
                refresh();
            }
        };
        const timer = setInterval(refresh, LINKS_REFRESH_MS);
        document.addEventListener('visibilitychange', refreshIfStale);

        return () => {
            clearInterval(timer);
            document.removeEventListener('visibilitychange', refreshIfStale);
        };
    }, []);
}

/** Відкритий курс (G17): що сталося з задачами, які перевіряє людина. */
const FREE_REVIEW_NOTES = {
    counted:
        'Це відкритий курс: розгорнуті розвʼязки перевірить викладач-волонтер. Перевірка може тривати кілька днів.',
    skipped_limit:
        'Ліміт перевірок викладачем цього місяця вичерпано, тож задачі з розгорнутим розвʼязком у цій роботі не перевіряються й на оцінку не впливають. Оцінка — за задачі з автоперевіркою.',
    skipped_late:
        'Роботу здано після дедлайну. У відкритому курсі такі роботи викладач не перевіряє, тож задачі з розгорнутим розвʼязком на оцінку не впливають. Оцінка — за задачі з автоперевіркою.',
};

/**
 * Здача учня (`/submissions/{id}`). Свою відкриту роботу учень розвʼязує;
 * здану, пропущену чи роботу дитини (батьки) — лише читає.
 */
export default function Show({ comments = [], submission }) {
    const { auth } = usePage().props;
    const roles = auth?.roles ?? [];

    useLinksRefresh();

    // Чужу здачу відкривають лише привʼязані батьки — тільки для читання.
    const forParent = submission.is_own === false;
    const isParentOnly = roles.includes('parent') && !roles.includes('student');
    // Розмова: викладач пише «червоною ручкою», учень відповідає. Батькам і в
    // архівному курсі — лише читати.
    const conversation = useComments(submission.id, comments);
    const thread = {
        ...conversation,
        readOnly: forParent || submission.assignment.course?.status === 'archived',
    };

    // «Перевірить волонтер» має сенс, лише поки робота чекає; після оцінки — зайве.
    const freeNote =
        submission.free_review === 'counted' && submission.status !== 'submitted'
            ? null
            : FREE_REVIEW_NOTES[submission.free_review];

    return (
        <AppLayout title={submission.assignment.title}>
            {freeNote && <Alert>{freeNote}</Alert>}
            {forParent || !submission.accepts_work ? (
                <ResultView
                    back={forParent || isParentOnly ? BACK_TO_CABINET : undefined}
                    comments={thread}
                    forParent={forParent}
                    submission={submission}
                />
            ) : (
                <Workspace comments={thread} key={submission.id} submission={submission} />
            )}
        </AppLayout>
    );
}
