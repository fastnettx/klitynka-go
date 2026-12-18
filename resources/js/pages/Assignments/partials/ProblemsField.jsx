import { DndContext, KeyboardSensor, PointerSensor, closestCenter, useSensor, useSensors } from '@dnd-kit/core';
import {
    SortableContext,
    arrayMove,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Button } from '@/components/Button/Button';
import { Icon } from '@/components/Icon/Icon';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { MathText } from '@/components/MathText/MathText';
import { ASSIGNMENT_LIMITS } from '@/constants/assignments';
import { answerTypeLabel, problemName } from '@/constants/problems';
import { plural } from '@/utils/plural';
import { totalPoints } from './assignmentPayload';

// Підказки для скрінрідера й клавіатури: dnd-kit за замовчуванням говорить англійською.
const SCREEN_READER_INSTRUCTIONS = {
    draggable:
        'Щоб перемістити задачу, натисніть пробіл, стрілками вгору й униз оберіть місце й натисніть пробіл ще раз. Esc — скасувати.',
};

function announcements(items) {
    const position = (id) => items.findIndex((item) => item.problem_id === id) + 1;

    return {
        onDragStart: ({ active }) => `Задачу ${position(active.id)} взято.`,
        onDragOver: ({ over }) => (over ? `Місце ${position(over.id)}.` : 'Поза списком.'),
        onDragEnd: ({ over }) =>
            over ? `Задачу поставлено на місце ${position(over.id)}.` : 'Задачу повернуто на місце.',
        onDragCancel: () => 'Переміщення скасовано.',
    };
}

function ProblemRow({ disabled, error, index, item, locked, onChangePoints, onRemove }) {
    const { attributes, listeners, setActivatorNodeRef, setNodeRef, transform, transition, isDragging } = useSortable({
        id: item.problem_id,
        disabled: locked || disabled,
    });
    const name = problemName(item.problem ?? {});

    return (
        <li
            className={`assignment-problem${isDragging ? ' is-dragging' : ''}`}
            ref={setNodeRef}
            style={{ transform: CSS.Transform.toString(transform), transition }}
        >
            {!locked && (
                <button
                    aria-label={`Перемістити задачу ${index + 1} «${name}»`}
                    className="assignment-problem-handle"
                    disabled={disabled}
                    ref={setActivatorNodeRef}
                    type="button"
                    {...attributes}
                    {...listeners}
                >
                    <Icon name="drag" size={20} />
                </button>
            )}

            <span aria-hidden="true" className="assignment-problem-number">
                {index + 1}
            </span>

            <span className="assignment-problem-main">
                {/* Задачу без назви впізнають за умовою — показуємо її початок. */}
                <span className="assignment-problem-title">
                    {item.problem?.title || <MathText inline>{item.problem?.statement ?? ''}</MathText>}
                </span>
                <span className="assignment-problem-meta">{answerTypeLabel(item.problem?.answer_type)}</span>
            </span>

            <span className="assignment-problem-points">
                <Input
                    disabled={disabled || locked}
                    error={error}
                    hideLabel
                    inputMode="numeric"
                    label={`Бали за задачу ${index + 1} «${name}»`}
                    max={ASSIGNMENT_LIMITS.points}
                    min={1}
                    onChange={(event) => onChangePoints(item.problem_id, event.target.value)}
                    type="number"
                    value={item.points}
                />
                <span aria-hidden="true" className="assignment-problem-unit">
                    б.
                </span>
            </span>

            {!locked && (
                <IconButton
                    disabled={disabled}
                    icon="trash"
                    label={`Прибрати задачу «${name}» із завдання`}
                    onClick={() => onRemove(item.problem_id)}
                />
            )}
        </li>
    );
}

/**
 * Задачі завдання: порядок перетягуванням (мишею, пальцем або з клавіатури),
 * бали за кожну й сума. Після видачі список лише для читання.
 */
export function ProblemsField({ disabled, errors, items, locked, onAdd, onChange }) {
    const sensors = useSensors(
        useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );

    const total = totalPoints(items);
    const listError = errors.problems;

    const handleDragEnd = ({ active, over }) => {
        if (!over || active.id === over.id) {
            return;
        }

        const from = items.findIndex((item) => item.problem_id === active.id);
        const to = items.findIndex((item) => item.problem_id === over.id);

        onChange(arrayMove(items, from, to));
    };

    const changePoints = (problemId, points) =>
        onChange(items.map((item) => (item.problem_id === problemId ? { ...item, points } : item)));

    const remove = (problemId) => onChange(items.filter((item) => item.problem_id !== problemId));

    return (
        <div className="assignment-problems">
            {items.length === 0 ? (
                <p className="field-hint">Задач поки немає. Додайте їх зі свого банку задач.</p>
            ) : (
                <DndContext
                    accessibility={{
                        announcements: announcements(items),
                        screenReaderInstructions: SCREEN_READER_INSTRUCTIONS,
                    }}
                    collisionDetection={closestCenter}
                    onDragEnd={handleDragEnd}
                    sensors={sensors}
                >
                    <SortableContext
                        items={items.map((item) => item.problem_id)}
                        strategy={verticalListSortingStrategy}
                    >
                        <ol className="assignment-problem-list">
                            {items.map((item, index) => (
                                <ProblemRow
                                    disabled={disabled}
                                    error={errors[`problems.${index}.points`] ?? errors[`problems.${index}.problem_id`]}
                                    index={index}
                                    item={item}
                                    key={item.problem_id}
                                    locked={locked}
                                    onChangePoints={changePoints}
                                    onRemove={remove}
                                />
                            ))}
                        </ol>
                    </SortableContext>
                </DndContext>
            )}

            {listError && (
                <p className="field-error" role="alert">
                    {listError}
                </p>
            )}

            <div className="assignment-problems-footer">
                <p className="assignment-total" aria-live="polite">
                    {plural(items.length, 'задача', 'задачі', 'задач')} · разом{' '}
                    <strong>{plural(total, 'бал', 'бали', 'балів')}</strong>
                </p>

                {!locked && (
                    <Button
                        disabled={disabled || items.length >= ASSIGNMENT_LIMITS.problems}
                        icon="plus"
                        onClick={onAdd}
                        size="sm"
                    >
                        Додати задачі з банку
                    </Button>
                )}
            </div>

            {locked && (
                <p className="field-hint">
                    Завдання вже видано, тож задачі й бали змінити не можна — інакше оцінки учнів розійдуться.
                </p>
            )}
        </div>
    );
}
