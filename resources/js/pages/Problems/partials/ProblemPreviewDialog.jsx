import { Button } from '@/components/Button/Button';
import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { MathText } from '@/components/MathText/MathText';
import { Modal } from '@/components/Modal/Modal';
import { ProblemAnswer } from '@/components/ProblemAnswer/ProblemAnswer';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { problemName } from '@/constants/problems';
import { ProblemBadges } from './ProblemBadges';

/** Задача повністю: умова, малюнки, правильна відповідь і розвʼязок. */
export function ProblemPreviewDialog({ onArchive, onClose, onDuplicate, problem }) {
    return (
        <Modal onClose={onClose} size="lg" title={problemName(problem)}>
            <div className="problem-preview-dialog">
                <ProblemBadges problem={problem} />

                <ProblemStatement figures={problem.figures} statement={problem.statement} />
                {problem.answer_type === 'matching' && (
                    <MatchingTexts options={problem.answer_spec.options} rows={problem.answer_spec.rows} />
                )}

                <section className="problem-preview-section">
                    <h3>Правильна відповідь</h3>
                    <ProblemAnswer spec={problem.answer_spec} type={problem.answer_type} />
                </section>

                {problem.solution && (
                    <section className="problem-preview-section">
                        <h3>Розвʼязок</h3>
                        <MathText>{problem.solution}</MathText>
                    </section>
                )}

                {problem.tags.length > 0 && (
                    <p className="problem-preview-tags">{problem.tags.map((tag) => `#${tag}`).join(' ')}</p>
                )}

                <div className="form-actions">
                    {problem.is_archived ? (
                        <Button icon="refresh" onClick={() => onArchive(problem)}>
                            Повернути з архіву
                        </Button>
                    ) : (
                        <>
                            <Button icon="copy" onClick={() => onDuplicate(problem)}>
                                Дублювати
                            </Button>
                            <Button icon="pencil" to={`/problems/${problem.id}`} variant="primary">
                                Змінити
                            </Button>
                        </>
                    )}
                </div>
            </div>
        </Modal>
    );
}
