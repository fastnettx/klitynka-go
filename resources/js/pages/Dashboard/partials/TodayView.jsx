import { Link } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { assignmentKindLabel } from '@/constants/assignments';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import { displayStatus } from '@/pages/Submissions/partials/answerState';

function deadlineText(submission, now) {
    const { due_at: dueAt } = submission.assignment;

    // На повернену роботу дедлайн не діє (рішення замовника, розділ 8).
    if (submission.attempt > 1) {
        return { text: 'на доопрацюванні — здайте, коли виправите', overdue: false };
    }

    if (!dueAt) {
        return { text: 'без дедлайну', overdue: false };
    }

    if (submission.is_missed) {
        return { text: `дедлайн минув ${formatDeadline(dueAt, now)}`, overdue: true };
    }

    if (new Date(dueAt) < now) {
        return { text: `прострочено, здати ще можна (дедлайн ${formatDeadline(dueAt, now)})`, overdue: true };
    }

    return { text: `до ${formatDeadline(dueAt, now)}`, overdue: false };
}

function TodoItem({ now, submission }) {
    const { assignment } = submission;
    const deadline = deadlineText(submission, now);
    const status = displayStatus(submission);

    return (
        <li className={`todo-item${deadline.overdue ? ' is-overdue' : ''}`}>
            <Link className="todo-item-link" href={`/submissions/${submission.id}`}>
                {assignment.title}
            </Link>
            <span className="todo-item-course">
                {[assignment.course.title, assignment.topic?.title].filter(Boolean).join(' · ')}
            </span>
            <span className="todo-item-meta">
                <StatusPill late={submission.is_late} status={status} />
                <span>{assignmentKindLabel(assignment.kind)}</span>
                <span>{plural(assignment.problems_count, 'задача', 'задачі', 'задач')}</span>
                <span className="todo-item-deadline">{deadline.text}</span>
            </span>
        </li>
    );
}

function DoneItem({ submission }) {
    return (
        <li className="todo-item">
            <Link className="todo-item-link" href={`/submissions/${submission.id}`}>
                {submission.assignment.title}
            </Link>
            <span className="todo-item-course">{submission.assignment.course.title}</span>
            <span className="todo-item-meta">
                <StatusPill late={submission.is_late} status={submission.status} />
                {submission.status === 'graded' && (
                    <GradeBadge
                        grade={submission.grade_12}
                        maxScore={submission.max_score}
                        percent={submission.percent}
                        score={submission.score}
                    />
                )}
            </span>
        </li>
    );
}

/**
 * «Сьогодні»: що зробити (повернуті першими, далі за дедлайном, пропущені
 * в кінці — порядок задає сервер) і нещодавно здане.
 */
export function TodayView({ now = new Date(), todo }) {
    if (todo.active.length === 0 && todo.done.length === 0) {
        return (
            <EmptyState
                action={
                    <Button to="/join" variant="primary">
                        Приєднатися до курсу
                    </Button>
                }
                title="Завдань поки немає"
            >
                Коли викладач видасть завдання, воно зʼявиться тут. Маєте код від викладача? Приєднайтеся до курсу.
            </EmptyState>
        );
    }

    return (
        <div className="today">
            <section aria-labelledby="today-active-heading" className="today-section">
                <h2 className="today-heading" id="today-active-heading">
                    Що зробити
                </h2>
                {todo.active.length === 0 ? (
                    <p className="field-hint">Усе здано. Нові завдання зʼявляться тут.</p>
                ) : (
                    <ul className="todo-list">
                        {todo.active.map((submission) => (
                            <TodoItem key={submission.id} now={now} submission={submission} />
                        ))}
                    </ul>
                )}
            </section>

            {todo.done.length > 0 && (
                <section aria-labelledby="today-done-heading" className="today-section">
                    <h2 className="today-heading" id="today-done-heading">
                        Нещодавно здані
                    </h2>
                    <ul className="todo-list">
                        {todo.done.map((submission) => (
                            <DoneItem key={submission.id} submission={submission} />
                        ))}
                    </ul>
                </section>
            )}
        </div>
    );
}
