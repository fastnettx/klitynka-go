import { subjectById } from './subjects';

/** Класи школи, як у валідації бекенду (1–11). */
export const GRADE_LEVELS = Array.from({ length: 11 }, (_, index) => index + 1);

export const ENROLLMENT_ROLES = {
    teacher: 'Викладач',
    assistant: 'Асистент',
    student: 'Учень',
};

/** Колір курсу: власний, якщо викладач його задав, інакше — колір предмета. */
export function courseColor(course) {
    return course?.color || subjectById(course?.subject).color;
}

/** «Алгебра · 8 клас» або просто «Алгебра». */
export function courseSubtitle(course) {
    const subject = subjectById(course?.subject).label;

    return course?.grade_level ? `${subject} · ${course.grade_level} клас` : subject;
}
