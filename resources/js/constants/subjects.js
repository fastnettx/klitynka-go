/** Предмети — як `App\Enums\Subject` на бекенді. Колір — токен із index.css. */
export const SUBJECTS = [
    { id: 'math', label: 'Математика', color: 'var(--subject-math)' },
    { id: 'algebra', label: 'Алгебра', color: 'var(--subject-algebra)' },
    { id: 'geometry', label: 'Геометрія', color: 'var(--subject-geometry)' },
];

export function subjectById(id) {
    return SUBJECTS.find((subject) => subject.id === id) ?? { id, label: id, color: 'var(--muted)' };
}
