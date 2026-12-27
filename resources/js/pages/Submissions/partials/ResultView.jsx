import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { Alert } from '@/components/Alert/Alert';
import { Card } from '@/components/Card/Card';
import { CommentThread } from '@/components/CommentThread/CommentThread';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { Icon } from '@/components/Icon/Icon';
import { ProblemAnswer } from '@/components/ProblemAnswer/ProblemAnswer';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { formatNumber, problemName } from '@/constants/problems';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import { AnswerDisplay } from './AnswerDisplay';
import { BACK_TO_CABINET } from './answerState';
import { PhotoField } from './PhotoField';
import { SubmissionHeader } from './SubmissionHeader';
import { TeacherFeedback } from './TeacherFeedback';

const RESULTS = {
    correct: { icon: 'check', label: 'Правильно', tone: 'is-correct' },
    incorrect: { icon: 'close', label: 'Неправильно', tone: 'is-incorrect' },
    partial: { icon: 'check', label: 'Частково правильно', tone: 'is-review' },
    needs_review: { icon: 'eye', label: 'Перевірив викладач', tone: 'is-review' },
};

/** Те саме для батьків: про дитину, без порад «ви зможете здати». */
function parentSummaryText(submission) {
    if (submission.status === 'returned') {
        return 'Викладач повернув цю спробу на доопрацювання. Тут бали й нотатки до неї; нову спробу дитина здає у своєму кабінеті.';
    }

    if (submission.is_missed) {
        return 'Дедлайн минув, роботу не здано — завдання пропущено.';
    }

    if (submission.status === 'submitted') {
        return 'Роботу здано. Оцінку поставить викладач, коли перевірить відповіді.';
    }

    if (!submission.submitted_at) {
        return submission.assignment.status === 'closed' ? 'Завдання закрите, роботу не здано.' : 'Роботу ще не здано.';
    }

    return null;
}

function summaryText(submission) {
    if (submission.status === 'returned') {
        return 'Викладач повернув цю спробу на доопрацювання. Нова спроба чекає у «Сьогодні» — тут лишилися бали й нотатки до цієї.';
    }

    if (submission.is_missed) {
        return 'Дедлайн минув, роботу не здано — завдання пропущено. Якщо викладач перенесе дедлайн, ви зможете здати.';
    }

    if (submission.assignment.status === 'closed' && !submission.submitted_at) {
        return 'Завдання закрите — здати його вже не можна.';
    }

    if (submission.status === 'submitted') {
        return 'Роботу здано. Оцінку поставить викладач, коли перевірить відповіді.';
    }

    // Не здано, не пропущено, завдання відкрите — лишається одна причина.
    if (!submission.submitted_at) {
        return 'Курс в архіві — здати роботу вже не можна.';
    }

    return null;
}

function answersHint(submission) {
    if (submission.answers_visible || submission.show_answers_after === 'never') {
        return null;
    }

    if (submission.show_answers_after === 'after_grade') {
        return 'Правильні відповіді зʼявляться, коли роботу оцінять.';
    }

    const { due_at: dueAt, allow_late: allowLate } = submission.assignment;

    // Незданій роботі — лише після закриття: дедлайн можуть перенести.
    return dueAt && !allowLate && !submission.is_missed
        ? `Правильні відповіді зʼявляться після дедлайну — ${formatDeadline(dueAt)}.`
        : 'Правильні відповіді зʼявляться, коли викладач закриє завдання.';
}

/**
 * Здана, оцінена чи пропущена робота: оцінка, відповіді учня, бали за кожну
 * задачу (після оцінювання) і правильні відповіді, якщо їх уже можна показати.
 * Батьки бачать тут будь-яку роботу дитини, і незданну теж, — лише для читання.
 */
export function ResultView({ back, comments, forParent = false, submission }) {
    const summary = forParent ? parentSummaryText(submission) : summaryText(submission);
    const hint = answersHint(submission);
    const isGraded = submission.status === 'graded';
    // Повернена спроба теж показує бали: учень бачить, за що повернули.
    const hasMarks = isGraded || submission.status === 'returned';

    return (
        <div className="submission-page">
            <SubmissionHeader back={back ?? (forParent ? BACK_TO_CABINET : undefined)} submission={submission} />

            {hasMarks && (
                <Card as="section" aria-label="Оцінка" className="submission-grade">
                    <p className="submission-grade-label">{isGraded ? 'Оцінка' : 'Бали цієї спроби'}</p>
                    <GradeBadge
                        grade={submission.grade_12}
                        maxScore={submission.max_score}
                        percent={submission.percent}
                        score={submission.score}
                    />
                </Card>
            )}

            {summary && <Alert tone={submission.is_missed ? 'error' : 'info'}>{summary}</Alert>}
            {hint && <p className="field-hint">{hint}</p>}

            <ol className="submission-problems">
                {submission.problems.map((problem, index) => {
                    const result = hasMarks ? RESULTS[problem.answer.result] : null;
                    const problemComments = comments.forProblem(problem.problem_id);
                    // Для розгорнутої відповіді показуємо лише зразок викладача, якщо він є.
                    const showCorrect =
                        submission.answers_visible &&
                        problem.correct_answer &&
                        problem.answer_type !== 'file' &&
                        (problem.answer_type !== 'text' || Boolean(problem.correct_answer.sample));

                    return (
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
                                        {hasMarks
                                            ? `${formatNumber(problem.answer.points)} з ${plural(problem.points, 'бал', 'бали', 'балів')}`
                                            : plural(problem.points, 'бал', 'бали', 'балів')}
                                    </span>
                                </header>

                                <ProblemStatement figures={problem.figures} statement={problem.statement} />
                                {problem.answer_type === 'matching' && (
                                    <MatchingTexts options={problem.options ?? []} rows={problem.rows ?? []} />
                                )}

                                <div className="submission-answer">
                                    <p className="field-label">{forParent ? 'Відповідь дитини' : 'Ваша відповідь'}</p>
                                    <AnswerDisplay problem={problem} value={problem.answer.value} />
                                    {result && (
                                        <p className={`answer-result ${result.tone}`}>
                                            <Icon name={result.icon} size={16} />
                                            {result.label}
                                        </p>
                                    )}
                                </div>

                                {problem.answer.photos.length > 0 && (
                                    <PhotoField
                                        disabled
                                        label="Фото розвʼязку"
                                        number={index + 1}
                                        photos={problem.answer.photos}
                                        required
                                    />
                                )}

                                <TeacherFeedback note={problem.answer.teacher_note} />

                                {problemComments.length > 0 && (
                                    <CommentThread
                                        comments={problemComments}
                                        composeLabel="Відповісти"
                                        disabled={comments.readOnly}
                                        onSend={(body) => comments.send(body, problem.problem_id)}
                                        title="Коментарі до задачі"
                                    />
                                )}

                                {showCorrect && (
                                    <div className="submission-correct">
                                        <p className="field-label">
                                            {problem.answer_type === 'text'
                                                ? 'Зразок відповіді'
                                                : 'Правильна відповідь'}
                                        </p>
                                        <ProblemAnswer spec={problem.correct_answer} type={problem.answer_type} />
                                    </div>
                                )}
                            </Card>
                        </li>
                    );
                })}
            </ol>

            <Card as="section" aria-label="Коментарі" className="submission-comments">
                <CommentThread
                    comments={comments.forProblem(null)}
                    composeLabel="Написати викладачу"
                    disabled={comments.readOnly}
                    emptyText={
                        comments.readOnly ? 'Коментарів немає.' : 'Є питання щодо перевірки? Напишіть викладачу.'
                    }
                    onSend={(body) => comments.send(body, null)}
                    title="Коментарі до роботи"
                />
            </Card>
        </div>
    );
}
