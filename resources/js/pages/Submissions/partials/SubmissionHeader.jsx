import { PageHeader } from '@/components/PageHeader/PageHeader';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { assignmentKindLabel } from '@/constants/assignments';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import { BACK_TO_TODAY, displayStatus } from './answerState';

export function SubmissionHeader({ back = BACK_TO_TODAY, submission }) {
    const { assignment } = submission;

    return (
        <PageHeader
            back={back}
            eyebrow={[assignment.course.title, assignment.topic?.title].filter(Boolean).join(' · ')}
            title={assignment.title}
        >
            <p className="submission-meta">
                <StatusPill late={submission.is_late} status={displayStatus(submission)} />
                <span>{assignmentKindLabel(assignment.kind)}</span>
                <span>{plural(assignment.problems_count, 'задача', 'задачі', 'задач')}</span>
                {/* Дедлайн на повернену роботу не діє — не показуємо його, щоб не лякати учня. */}
                {submission.attempt > 1 ? (
                    <span>доопрацювання — без дедлайну</span>
                ) : assignment.due_at ? (
                    <span>до {formatDeadline(assignment.due_at)}</span>
                ) : (
                    <span>без дедлайну</span>
                )}
            </p>
        </PageHeader>
    );
}
