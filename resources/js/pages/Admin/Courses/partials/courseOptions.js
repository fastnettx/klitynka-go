import { SUBJECTS } from '@/constants/subjects';

/** Стани курсу в адмінці — як у Filament. */
export const COURSE_STATUSES = [
    { value: 'active', label: 'Активний' },
    { value: 'archived', label: 'В архіві' },
];

/** Предмети, якщо сервер не передав `subjects`. */
export const DEFAULT_SUBJECTS = SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label }));

/** Предмет у рядку може прийти рядком (`algebra`) або `{ value, label }`. */
export function subjectLabel(subject, subjects = DEFAULT_SUBJECTS) {
    if (subject && typeof subject === 'object') {
        return subject.label ?? subject.value;
    }

    return subjects.find((option) => option.value === subject)?.label ?? subject ?? '—';
}
