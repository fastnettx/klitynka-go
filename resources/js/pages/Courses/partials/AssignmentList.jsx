import { Link } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { ASSIGNMENT_STATUSES, assignmentKindLabel } from '@/constants/assignments';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';

/** Завдання під темою: статус, тип, дедлайн і скільки здали. */
export function AssignmentList({ assignments, className = '', courseId }) {
    return (
        <ul className={`assignment-list ${className}`.trim()}>
            {assignments.map((assignment) => {
                const status = ASSIGNMENT_STATUSES[assignment.status];

                return (
                    <li className="assignment-item" key={assignment.id}>
                        <Link
                            className="assignment-item-link"
                            href={`/courses/${courseId}/assignments/${assignment.id}`}
                        >
                            {assignment.title}
                        </Link>
                        <span className="assignment-item-meta">
                            <Badge dot tone={status?.tone}>
                                {status?.label ?? assignment.status}
                            </Badge>
                            <span>{assignmentKindLabel(assignment.kind)}</span>
                            {assignment.due_at && <span>до {formatDeadline(assignment.due_at)}</span>}
                            {assignment.status === 'draft' ? (
                                <span>{plural(assignment.problems_count, 'задача', 'задачі', 'задач')}</span>
                            ) : (
                                <span>
                                    здали {assignment.submitted_count}/{assignment.submissions_count}
                                </span>
                            )}
                        </span>
                    </li>
                );
            })}
        </ul>
    );
}
