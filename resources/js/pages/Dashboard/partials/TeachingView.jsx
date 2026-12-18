import { Link } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';

/**
 * Головна викладача: скільки робіт чекає перевірки (по курсах, з переходом
 * у чергу), найближчі дедлайни й учні, що не здали вчасно. Дані — prop
 * `teaching` від сервера.
 */
export function TeachingView({ now = new Date(), overview }) {
    if (overview.courses.length === 0) {
        return (
            <EmptyState
                action={
                    <Button to="/courses" variant="primary">
                        До курсів
                    </Button>
                }
                title="Активних курсів поки немає"
            >
                Створіть курс і видайте завдання — тут зʼявляться роботи на перевірку й дедлайни.
            </EmptyState>
        );
    }

    return (
        <div className="today">
            <Card as="section" aria-labelledby="teaching-pending-heading" className="teaching-pending">
                <h2 className="today-heading" id="teaching-pending-heading">
                    Чекають перевірки: <span className="teaching-pending-count">{overview.pending_review}</span>
                </h2>
                <ul className="teaching-courses">
                    {overview.courses.map((course) => (
                        <li key={course.id}>
                            <Link href={`/courses/${course.id}/review`}>{course.title}</Link>
                            <span className="todo-item-course">
                                {course.pending_review > 0
                                    ? plural(course.pending_review, 'робота', 'роботи', 'робіт')
                                    : 'усе перевірено'}
                            </span>
                        </li>
                    ))}
                </ul>
            </Card>

            <section aria-labelledby="teaching-upcoming-heading" className="today-section">
                <h2 className="today-heading" id="teaching-upcoming-heading">
                    Найближчі дедлайни
                </h2>
                {overview.upcoming.length === 0 ? (
                    <p className="field-hint">Найближчого тижня дедлайнів немає.</p>
                ) : (
                    <ul className="todo-list">
                        {overview.upcoming.map((assignment) => (
                            <li className="todo-item" key={assignment.id}>
                                <Link
                                    className="todo-item-link"
                                    href={`/courses/${assignment.course.id}/assignments/${assignment.id}`}
                                >
                                    {assignment.title}
                                </Link>
                                <span className="todo-item-course">{assignment.course.title}</span>
                                <span className="todo-item-meta">
                                    <span>до {formatDeadline(assignment.due_at, now)}</span>
                                    <span>
                                        здали {assignment.handed_in_count} з {assignment.recipients_count}
                                    </span>
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section aria-labelledby="teaching-overdue-heading" className="today-section">
                <h2 className="today-heading" id="teaching-overdue-heading">
                    Не здали вчасно{overview.overdue_count > 0 && `: ${overview.overdue_count}`}
                </h2>
                {overview.overdue.length === 0 ? (
                    <p className="field-hint">Боржників немає.</p>
                ) : (
                    <ul className="todo-list">
                        {overview.overdue.map((item) => (
                            <li className="todo-item is-overdue" key={item.submission_id}>
                                <Link
                                    className="todo-item-link"
                                    href={`/courses/${item.course.id}/students/${item.student.id}`}
                                >
                                    {item.student.name}
                                </Link>
                                <span className="todo-item-course">
                                    {item.assignment.title} · {item.course.title}
                                </span>
                                <span className="todo-item-meta">
                                    <span>дедлайн минув {formatDeadline(item.assignment.due_at, now)}</span>
                                    {item.assignment.allow_late && <span>здати ще можна</span>}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
                {overview.overdue_count > overview.overdue.length && (
                    <p className="field-hint">Показано найдавніші {overview.overdue.length}.</p>
                )}
            </section>
        </div>
    );
}
