/** Типи завдання — як `App\Enums\AssignmentKind` на бекенді. */
export const ASSIGNMENT_KINDS = [
    { value: 'homework', label: 'Домашнє завдання' },
    { value: 'classwork', label: 'Класна робота' },
    { value: 'test', label: 'Контрольна' },
];

export function assignmentKindLabel(kind) {
    return ASSIGNMENT_KINDS.find((item) => item.value === kind)?.label ?? kind;
}

/** Коли учень бачить правильні відповіді — `App\Enums\ShowAnswersAfter`. */
export const SHOW_ANSWERS_OPTIONS = [
    { value: 'after_grade', label: 'Після оцінювання' },
    { value: 'after_due', label: 'Після дедлайну' },
    { value: 'never', label: 'Не показувати' },
];

/** Статус завдання — `App\Enums\AssignmentStatus`. Колір завжди разом із текстом. */
export const ASSIGNMENT_STATUSES = {
    draft: { label: 'Чернетка', tone: 'warning' },
    published: { label: 'Видано', tone: 'accent' },
    closed: { label: 'Закрито', tone: 'neutral' },
};

/** Межі — як у валідації бекенду (`Assignment::MAX_*`, `AssignmentFieldsRequest`). */
export const ASSIGNMENT_LIMITS = {
    title: 160,
    instructions: 10000,
    problems: 50,
    points: 100,
    attempts: 5,
};
