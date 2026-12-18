import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { CommentThread } from '@/components/CommentThread/CommentThread';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { MathText } from '@/components/MathText/MathText';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { problemName } from '@/constants/problems';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import { AnswerField } from './AnswerField';
import { isAnswered, unansweredNumbers } from './answerState';
import { PhotoField } from './PhotoField';
import { SubmissionHeader } from './SubmissionHeader';
import { TeacherFeedback } from './TeacherFeedback';

const SAVE_STATUS = {
    idle: 'Відповіді зберігаються самі',
    saving: 'Зберігаємо…',
    saved: 'Усе збережено',
};

function SaveIndicator({ error, onRetry, status }) {
    if (status === 'error') {
        return (
            <p className="save-indicator is-error" role="status">
                Не збережено. {error}{' '}
                <Button onClick={onRetry} size="sm" variant="ghost">
                    Повторити
                </Button>
            </p>
        );
    }

    return (
        <p className={`save-indicator is-${status}`} role="status">
            {SAVE_STATUS[status]}
        </p>
    );
}

function lateNotice(submission) {
    const { due_at: dueAt } = submission.assignment;

    // Повернену роботу здають без огляду на дедлайн.
    if (submission.attempt > 1 || !dueAt || new Date(dueAt) > new Date()) {
        return null;
    }

    return `Дедлайн минув ${formatDeadline(dueAt)}. Здати ще можна, але робота буде позначена як здана із запізненням.`;
}

/**
 * Розвʼязування: усі задачі списком, поле за типом відповіді, фото,
 * автозбереження й «Здати» з підтвердженням.
 */
export function SolveView({
    autosave,
    comments,
    onChangeAnswer,
    onDeletePhoto,
    onSubmit,
    onUploadPhoto,
    photos,
    submission,
    uploading = false,
    values,
}) {
    const [confirm, setConfirm] = useState(null);
    const [submitError, setSubmitError] = useState('');
    const [isPreparing, setIsPreparing] = useState(false);
    const { problems } = submission;
    const answeredCount = problems.filter((problem) =>
        isAnswered(problem, values[problem.problem_id], photos[problem.problem_id]),
    ).length;
    const late = lateNotice(submission);

    const handleSubmitClick = async () => {
        setSubmitError('');
        setIsPreparing(true);
        const saved = await autosave.flush();
        setIsPreparing(false);

        if (!saved) {
            setSubmitError('Не всі відповіді збережено. Перевірте звʼязок і спробуйте ще раз.');

            return;
        }

        setConfirm({ unanswered: unansweredNumbers(problems, values, photos) });
    };

    return (
        <div className="submission-page">
            <SubmissionHeader submission={submission} />

            {submission.instructions && (
                <Card as="section" aria-label="Пояснення викладача" className="submission-instructions">
                    <MathText>{submission.instructions}</MathText>
                </Card>
            )}

            {late && <Alert>{late}</Alert>}

            {submission.previous_attempt && (
                <Card as="section" aria-label="Повернуто на доопрацювання" className="submission-grade">
                    <p className="submission-grade-label">Викладач повернув роботу на доопрацювання</p>
                    <GradeBadge
                        grade={submission.previous_attempt.grade_12}
                        maxScore={submission.previous_attempt.max_score}
                        percent={submission.previous_attempt.percent}
                        score={submission.previous_attempt.score}
                    />
                    <p className="field-hint">
                        Ваші відповіді вже тут — виправте потрібне за нотатками й коментарями викладача і здайте знову.
                        Дедлайн на повернену роботу не діє.
                    </p>
                </Card>
            )}

            <ol className="submission-problems">
                {problems.map((problem, index) => (
                    <li key={problem.problem_id}>
                        <Card
                            as="article"
                            aria-labelledby={`problem-${problem.problem_id}`}
                            className="submission-problem"
                        >
                            <header className="submission-problem-header">
                                <h2 id={`problem-${problem.problem_id}`}>
                                    Задача {index + 1}
                                    {problem.title && (
                                        <span className="submission-problem-title"> · {problemName(problem)}</span>
                                    )}
                                </h2>
                                <span className="submission-problem-points">
                                    {plural(problem.points, 'бал', 'бали', 'балів')}
                                </span>
                            </header>

                            <ProblemStatement figures={problem.figures} statement={problem.statement} />

                            {problem.previous && (
                                <TeacherFeedback
                                    label="Викладач, попередня спроба"
                                    maxPoints={problem.points}
                                    note={problem.previous.teacher_note}
                                    points={problem.previous.points}
                                />
                            )}

                            <AnswerField
                                number={index + 1}
                                onChange={(value) => onChangeAnswer(problem, value)}
                                problem={problem}
                                value={values[problem.problem_id]}
                            />

                            <PhotoField
                                label={problem.answer_type === 'file' ? 'Фото розвʼязку' : 'Фото ходу розвʼязку'}
                                number={index + 1}
                                onDelete={(photo) => onDeletePhoto(problem, photo)}
                                onUpload={(file) => onUploadPhoto(problem, file)}
                                photos={photos[problem.problem_id] ?? []}
                                required={problem.answer_type === 'file'}
                            />

                            {comments.forProblem(problem.problem_id).length > 0 && (
                                <CommentThread
                                    comments={comments.forProblem(problem.problem_id)}
                                    composeLabel="Відповісти"
                                    disabled={comments.readOnly}
                                    onSend={(body) => comments.send(body, problem.problem_id)}
                                    title="Коментарі до задачі"
                                />
                            )}
                        </Card>
                    </li>
                ))}
            </ol>

            <Card as="section" aria-label="Коментарі" className="submission-comments">
                <CommentThread
                    comments={comments.forProblem(null)}
                    composeLabel="Написати викладачу"
                    disabled={comments.readOnly}
                    emptyText="Є питання до завдання? Напишіть викладачу."
                    onSend={(body) => comments.send(body, null)}
                    title="Коментарі до роботи"
                />
            </Card>

            <div className="submission-footer">
                <div className="submission-footer-status">
                    <p className="submission-progress">
                        Відповіли на {answeredCount} з {problems.length}
                    </p>
                    <SaveIndicator error={autosave.error} onRetry={autosave.retry} status={autosave.status} />
                </div>
                {/* Поки фото летить на сервер, здача його б не врахувала. */}
                <Button
                    icon="check"
                    loading={isPreparing || uploading}
                    loadingText={uploading ? 'Завантажуємо фото…' : 'Зберігаємо…'}
                    onClick={handleSubmitClick}
                    variant="primary"
                >
                    Здати роботу
                </Button>
            </div>

            {submitError && <Alert tone="error">{submitError}</Alert>}

            {confirm && (
                <ConfirmDialog
                    confirmLabel="Здати роботу"
                    onCancel={() => setConfirm(null)}
                    onConfirm={onSubmit}
                    title={`Здати «${submission.assignment.title}»?`}
                    tone="primary"
                >
                    {confirm.unanswered.length > 0 ? (
                        <p className="submit-unanswered">
                            Без відповіді:{' '}
                            <strong>{confirm.unanswered.map((number) => `задача ${number}`).join(', ')}</strong>. За них
                            буде 0 балів.
                        </p>
                    ) : (
                        <p>Відповіді є на всі задачі.</p>
                    )}
                    <p className="field-hint">Після здачі змінити відповіді не можна.</p>
                </ConfirmDialog>
            )}
        </div>
    );
}
