import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { Link } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { CommentThread } from '@/components/CommentThread/CommentThread';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { PhotoViewer } from '@/components/PhotoViewer/PhotoViewer';
import { ProblemAnswer } from '@/components/ProblemAnswer/ProblemAnswer';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { Textarea } from '@/components/Textarea/Textarea';
import { formatNumber, problemName } from '@/constants/problems';
import { AUTO_RESULTS, COMMENT_TEMPLATES } from '@/constants/review';
import { translateError } from '@/i18n/errors.uk';
import { AnswerDisplay } from '@/pages/Submissions/partials/AnswerDisplay';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import { liveTotals, pointsError } from '@/utils/reviewTotals';

/** Чому зараз не можна оцінити — словами для викладача. */
function blockText(submission) {
    if (submission.status === 'returned') {
        return 'Цю спробу повернуто на доопрацювання — учень працює над новою. Тут лишилися бали й нотатки як історія.';
    }

    if (submission.status === 'assigned' || submission.status === 'in_progress') {
        return 'Учень ще не здав цю роботу.';
    }

    return submission.grade_block ? translateError(submission.grade_block) : null;
}

function ReviewProblem({
    comments,
    commentsClosed,
    disabled,
    error,
    index,
    mark,
    onChangeMark,
    onSendComment,
    problem,
}) {
    const { answer } = problem;
    const auto = AUTO_RESULTS[answer.auto_result];
    const fieldError = pointsError(problem, mark.points) ?? error;
    const hasCorrect =
        problem.answer_type !== 'file' && (problem.answer_type !== 'text' || Boolean(problem.correct_answer?.sample));

    return (
        <li>
            <Card as="article" aria-labelledby={`review-problem-${problem.problem_id}`} className="review-problem">
                <div className="review-problem-work">
                    <header className="submission-problem-header">
                        <h2 id={`review-problem-${problem.problem_id}`}>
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
                    {problem.answer_type === 'matching' && (
                        <MatchingTexts options={problem.options ?? []} rows={problem.rows ?? []} />
                    )}

                    <div className="submission-answer">
                        <p className="field-label">Відповідь учня</p>
                        <AnswerDisplay problem={problem} value={answer.value} />
                        {auto && <Badge tone={auto.tone}>{auto.label}</Badge>}
                    </div>

                    {answer.photos.length > 0 && (
                        <div className="review-photos">
                            <p className="field-label">Фото розвʼязку</p>
                            <PhotoViewer label={`Фото до задачі ${index + 1}`} photos={answer.photos} />
                        </div>
                    )}

                    {hasCorrect && (
                        <details className="review-correct">
                            <summary>
                                {problem.answer_type === 'text' ? 'Зразок відповіді' : 'Правильна відповідь'}
                            </summary>
                            <ProblemAnswer spec={problem.correct_answer} type={problem.answer_type} />
                        </details>
                    )}
                </div>

                <div className="review-problem-marks">
                    <div className="review-points">
                        <Input
                            disabled={disabled}
                            error={fieldError}
                            hint={
                                answer.auto_points === null || answer.auto_points === undefined
                                    ? `Від 0 до ${problem.points}, можна дробом: 1,5`
                                    : `Автоперевірка: ${formatNumber(answer.auto_points)}. Порожньо — лишити її бал.`
                            }
                            inputMode="decimal"
                            label={`Бал (з ${problem.points})`}
                            onChange={(event) => onChangeMark(problem.problem_id, { points: event.target.value })}
                            value={mark.points}
                        />
                        <div className="review-points-quick">
                            <Button
                                aria-label={`Задача ${index + 1}: 0 балів`}
                                disabled={disabled}
                                onClick={() => onChangeMark(problem.problem_id, { points: '0' })}
                                size="sm"
                                variant="ghost"
                            >
                                0
                            </Button>
                            <Button
                                aria-label={`Задача ${index + 1}: усі ${plural(problem.points, 'бал', 'бали', 'балів')}`}
                                disabled={disabled}
                                onClick={() => onChangeMark(problem.problem_id, { points: String(problem.points) })}
                                size="sm"
                                variant="ghost"
                            >
                                {problem.points}
                            </Button>
                        </div>
                    </div>

                    <Textarea
                        disabled={disabled}
                        hint="Учень побачить її поруч із балом."
                        label="Нотатка до задачі"
                        maxLength={1000}
                        onChange={(event) => onChangeMark(problem.problem_id, { note: event.target.value })}
                        rows={2}
                        value={mark.note}
                    />

                    <CommentThread
                        comments={comments}
                        composeLabel="Коментар до задачі"
                        disabled={commentsClosed}
                        onSend={onSendComment}
                        templates={COMMENT_TEMPLATES}
                        title="Коментарі до задачі"
                    />
                </div>
            </Card>
        </li>
    );
}

/**
 * Екран перевірки: зліва умова й відповідь учня (фото збільшується й
 * обертається), справа бали, нотатка й коментарі до кожної задачі. Унизу —
 * живий підсумок і «Оцінити» / «Повернути на доопрацювання».
 */
export function ReviewView({
    backTo,
    comments,
    commentsClosed,
    errors,
    isBusy,
    marks,
    nextTo,
    onChangeMark,
    onGrade,
    onReturn,
    submission,
}) {
    const { assignment, student } = submission;
    const block = blockText(submission);
    const canGrade = submission.grade_block === null || submission.grade_block === undefined;
    const returnBlock = submission.return_block ?? null;
    const totals = liveTotals(
        submission.problems,
        Object.fromEntries(Object.entries(marks).map(([id, mark]) => [id, mark.points])),
        assignment.course.grading_scale ?? [],
    );
    const hasFieldErrors = submission.problems.some((problem) =>
        pointsError(problem, marks[problem.problem_id]?.points),
    );
    const justReviewed = submission.status === 'graded' || submission.status === 'returned';

    return (
        <div className="review-page">
            <PageHeader back={backTo} eyebrow={`${assignment.course.title} · ${assignment.title}`} title={student.name}>
                <p className="submission-meta">
                    <StatusPill late={submission.is_late} status={submission.status} />
                    <GroupBadge group={student.group} />
                    <span>
                        Спроба {submission.attempt} з {assignment.attempts_limit}
                    </span>
                    {submission.submitted_at && <span>здано {formatDeadline(submission.submitted_at)}</span>}
                </p>
            </PageHeader>

            {(submission.attempts ?? []).length > 1 && (
                <nav aria-label="Спроби" className="review-attempts">
                    {submission.attempts.map((attempt) =>
                        attempt.id === submission.id ? (
                            <span aria-current="page" className="review-attempt is-current" key={attempt.id}>
                                Спроба {attempt.attempt}
                            </span>
                        ) : (
                            <Link
                                className="review-attempt"
                                href={`/review/${attempt.id}${backTo.query ?? ''}`}
                                key={attempt.id}
                            >
                                Спроба {attempt.attempt}
                            </Link>
                        ),
                    )}
                </nav>
            )}

            {block && <Alert>{block}</Alert>}

            <ol className="submission-problems">
                {submission.problems.map((problem, index) => (
                    <ReviewProblem
                        comments={comments.forProblem(problem.problem_id)}
                        commentsClosed={commentsClosed}
                        disabled={!canGrade || isBusy}
                        error={errors[`problems.${index}.teacher_points`]?.[0]}
                        index={index}
                        key={problem.problem_id}
                        mark={marks[problem.problem_id]}
                        onChangeMark={onChangeMark}
                        onSendComment={(body) => comments.send(body, problem.problem_id)}
                        problem={problem}
                    />
                ))}
            </ol>

            <Card as="section" aria-label="Коментарі до роботи" className="review-general">
                <CommentThread
                    comments={comments.forProblem(null)}
                    composeLabel="Коментар до роботи"
                    disabled={commentsClosed}
                    emptyText="Коментарів до всієї роботи ще немає."
                    onSend={(body) => comments.send(body, null)}
                    templates={COMMENT_TEMPLATES}
                    title="Коментарі до роботи"
                />
            </Card>

            <div aria-label="Підсумок" className="review-footer" role="region">
                <div className="review-total">
                    <span className="field-label">{justReviewed && !canGrade ? 'Підсумок спроби' : 'Підсумок'}</span>
                    {/* Поки в полі помилка, підсумок не рахуємо: інакше він показав би оцінку за бали, яких не буде. */}
                    {hasFieldErrors ? (
                        <span className="field-error">Виправте бали, щоб побачити підсумок</span>
                    ) : (
                        <GradeBadge
                            grade={totals.grade}
                            maxScore={totals.maxScore}
                            percent={totals.percent}
                            score={totals.score}
                        />
                    )}
                    {canGrade && !hasFieldErrors && totals.unchecked > 0 && (
                        <span className="field-hint">
                            Без балу: {plural(totals.unchecked, 'задача', 'задачі', 'задач')}
                        </span>
                    )}
                </div>

                <div className="review-actions">
                    {canGrade && (
                        <>
                            <Button
                                disabled={isBusy || hasFieldErrors || returnBlock !== null}
                                onClick={onReturn}
                                title={returnBlock ? translateError(returnBlock) : undefined}
                            >
                                Повернути на доопрацювання
                            </Button>
                            <Button
                                disabled={hasFieldErrors || totals.unchecked > 0}
                                icon="check"
                                loading={isBusy}
                                loadingText="Зберігаємо…"
                                onClick={onGrade}
                                variant="primary"
                            >
                                {submission.status === 'graded' ? 'Оцінити знову' : 'Оцінити'}
                            </Button>
                        </>
                    )}
                    {nextTo ? (
                        <Button
                            icon="arrowRight"
                            to={nextTo}
                            variant={canGrade && submission.status !== 'graded' ? 'ghost' : 'primary'}
                        >
                            Наступна здача
                        </Button>
                    ) : (
                        justReviewed && (
                            <Button to={backTo.to} variant="ghost">
                                До черги
                            </Button>
                        )
                    )}
                </div>
            </div>

            {errors.submission && <Alert tone="error">{errors.submission.join(' ')}</Alert>}
            {canGrade && returnBlock && returnBlock !== submission.grade_block && (
                <p className="field-hint">{translateError(returnBlock)}</p>
            )}
        </div>
    );
}
