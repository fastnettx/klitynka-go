import { Input } from '@/components/Input/Input';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { GRADE_LEVELS } from '@/constants/courses';
import { SUBJECTS } from '@/constants/subjects';

const SUBJECT_OPTIONS = SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label }));
const GRADE_OPTIONS = [
    { value: '', label: 'Не вказано' },
    ...GRADE_LEVELS.map((grade) => ({ value: String(grade), label: `${grade} клас` })),
];

export const EMPTY_COURSE_FORM = {
    title: '',
    subject: SUBJECTS[0].id,
    grade_level: '',
    description: '',
    color: null,
};

export const COURSE_FIELDS = ['title', 'subject', 'grade_level', 'description'];

/** Поля форми з курсу, що прийшов у props. */
export function courseToForm(course) {
    return {
        title: course.title ?? '',
        subject: course.subject ?? SUBJECTS[0].id,
        grade_level: course.grade_level ? String(course.grade_level) : '',
        description: course.description ?? '',
        // Поля кольору у формі немає, але PUT — повна заміна: несемо наявний колір назад.
        color: course.color ?? null,
    };
}

/** Тіло запиту з полів форми. */
export function formToPayload(form) {
    return {
        title: form.title.trim(),
        subject: form.subject,
        grade_level: form.grade_level ? Number(form.grade_level) : null,
        description: form.description.trim() || null,
        color: form.color ?? null,
    };
}

/**
 * Поля курсу — однакові в діалозі створення й у налаштуваннях. Стан тримає
 * `useForm` того, хто викликає; `errors` — уже перекладені.
 */
export function CourseFields({ disabled = false, errors = {}, form }) {
    const field = (name) => ({
        disabled,
        error: errors[name],
        name,
        onChange: (event) => {
            form.setData(name, event.target.value);
            form.clearErrors(name);
        },
        value: form.data[name],
    });

    return (
        <>
            <Input label="Назва курсу" placeholder="Наприклад: Алгебра 8 клас" {...field('title')} />

            <div className="course-fields-row">
                <Select label="Предмет" options={SUBJECT_OPTIONS} {...field('subject')} />
                <Select label="Клас" options={GRADE_OPTIONS} {...field('grade_level')} />
            </div>

            <Textarea
                hint="Необовʼязково. Учні побачать його на сторінці курсу."
                label="Опис"
                {...field('description')}
            />
        </>
    );
}
