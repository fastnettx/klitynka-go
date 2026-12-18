import { Badge } from '@/components/Badge/Badge';
import { answerTypeLabel, difficultyLabel } from '@/constants/problems';
import { subjectById } from '@/constants/subjects';
import { plural } from '@/utils/plural';

/** Позначки задачі: предмет, тип відповіді, складність, бали. Колір предмета — разом із назвою. */
export function ProblemBadges({ problem }) {
    const subject = subjectById(problem.subject);

    return (
        <span className="problem-badges">
            <Badge color={subject.color} dot>
                {subject.label}
            </Badge>
            <Badge>{answerTypeLabel(problem.answer_type)}</Badge>
            {problem.difficulty && <Badge>{difficultyLabel(problem.difficulty)}</Badge>}
            <Badge>{plural(problem.default_points, 'бал', 'бали', 'балів')}</Badge>
        </span>
    );
}
