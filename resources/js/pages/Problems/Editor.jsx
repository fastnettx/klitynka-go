import { router } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { firstError, visit } from '@/utils/inertiaVisit';
import { EMPTY_PROBLEM_FORM, problemToForm } from './partials/problemPayload';
import { ProblemForm } from './partials/ProblemForm';
import './ProblemEditor.css';

const BACK = { label: 'До банку задач', to: '/problems' };
const NO_FIGURES = [];

/**
 * Малюнок іде на сервер одразу; відповідь — та сама сторінка з оновленою
 * задачею в props. Стан форми при цьому не губиться (preserveState).
 */
function uploadFigure(problemId, file) {
    return new Promise((resolve, reject) => {
        router.post(
            `/problems/${problemId}/figures`,
            { file },
            {
                forceFormData: true,
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => resolve(),
                onError: (errors) =>
                    reject(new Error(translateMessage(errors.file) ?? (firstError(errors) || FALLBACK_MESSAGE))),
                onFinish: () => resolve(),
            },
        );
    });
}

/**
 * Створення (`/problems/create`, `problem: null`) і редагування
 * (`/problems/{id}`) задачі. Нова задача після збереження відкривається на
 * редагування — щоб одразу додати малюнки, яким потрібен id задачі.
 */
export default function Editor({ problem = null, tags = [] }) {
    const isNew = !problem;
    const title = isNew ? 'Нова задача' : problem.title || 'Задача без назви';

    const figureHandlers = {
        onUpload: (file) => uploadFigure(problem.id, file),
        onDelete: (figure) => visit('delete', `/problems/${problem.id}/figures/${figure.id}`),
    };

    return (
        <AppLayout title={title}>
            <div className="problem-editor-page">
                <PageHeader back={BACK} eyebrow="Банк задач" title={title} />

                {problem?.is_archived && (
                    <Alert>
                        Задача в архіві. Щоб вона знову була серед активних, поверніть її з архіву в банку задач.
                    </Alert>
                )}

                <ProblemForm
                    answerLocked={Boolean(problem?.answer_locked)}
                    figureHandlers={figureHandlers}
                    figures={problem?.figures ?? NO_FIGURES}
                    initialForm={isNew ? EMPTY_PROBLEM_FORM : problemToForm(problem)}
                    // Після створення сервер відкриває ту саму сторінку вже з задачею:
                    // нова форма, а не стара порожня.
                    key={problem?.id ?? 'new'}
                    problemId={problem?.id}
                    submitLabel={isNew ? 'Зберегти задачу' : 'Зберегти зміни'}
                    tagSuggestions={tags}
                />
            </div>
        </AppLayout>
    );
}
