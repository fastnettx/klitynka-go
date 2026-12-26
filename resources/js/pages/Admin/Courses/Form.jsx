import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { AdminForm, AdminFormWide } from '@/components/AdminForm/AdminForm';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { GRADE_LEVELS } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { COURSE_STATUSES, DEFAULT_SUBJECTS } from './partials/courseOptions';
import { DeleteCourseDialog } from './partials/DeleteCourseDialog';

const FIELDS = ['title', 'subject', 'grade_level', 'teacher_id', 'status', 'description'];
const GRADE_OPTIONS = [
    { value: '', label: 'Не вказано' },
    ...GRADE_LEVELS.map((grade) => ({ value: String(grade), label: String(grade) })),
];

/**
 * Створення й редагування курсу в адмінці. Викладача можна змінити лише тут:
 * попередній лишається в курсі асистентом. Видалити — лише курс в архіві.
 */
export default function Form({ can: pageCan, course = null, subjects = DEFAULT_SUBJECTS, teachers = [] }) {
    const can = useAdminCan(pageCan);
    const isEdit = Boolean(course);
    const [isDeleting, setIsDeleting] = useState(false);

    const form = useForm({
        title: course?.title ?? '',
        subject: course?.subject?.value ?? course?.subject ?? subjects[0]?.value ?? 'math',
        grade_level: course?.grade_level ? String(course.grade_level) : '',
        teacher_id: String(course?.teacher_id ?? course?.teacher?.id ?? ''),
        status: course?.status ?? 'active',
        description: course?.description ?? '',
    });

    const errors = translateFormErrors(form.errors);
    const otherError = Object.entries(errors).find(([field]) => !FIELDS.includes(field))?.[1];
    const canDelete = isEdit && Boolean(can.delete) && (course.can_delete ?? course.status === 'archived');

    const submit = () => {
        form.transform((data) => ({
            ...data,
            title: data.title.trim(),
            grade_level: data.grade_level === '' ? null : Number(data.grade_level),
            teacher_id: data.teacher_id === '' ? null : Number(data.teacher_id),
            description: data.description.trim() === '' ? null : data.description,
        }));

        if (isEdit) {
            form.put(`/admin/courses/${course.id}`, { preserveScroll: true });
        } else {
            form.post('/admin/courses');
        }
    };

    const title = isEdit ? course.title : 'Створити курс';

    return (
        <AdminLayout title={title}>
            <PageHeader
                actions={
                    canDelete && (
                        <Button icon="trash" onClick={() => setIsDeleting(true)} variant="danger">
                            Видалити
                        </Button>
                    )
                }
                back={{ label: 'Курси', to: '/admin/courses' }}
                eyebrow="Курси"
                title={title}
            />

            <AdminForm
                cancelHref="/admin/courses"
                error={otherError}
                onSubmit={submit}
                processing={form.processing}
                submitLabel={isEdit ? 'Зберегти' : 'Створити'}
            >
                <Input
                    error={errors.title}
                    label="Назва"
                    maxLength={255}
                    onChange={(event) => form.setData('title', event.target.value)}
                    required
                    value={form.data.title}
                />
                <Select
                    error={errors.subject}
                    label="Предмет"
                    onChange={(event) => form.setData('subject', event.target.value)}
                    options={subjects}
                    required
                    value={form.data.subject}
                />
                <Select
                    error={errors.grade_level}
                    label="Клас"
                    onChange={(event) => form.setData('grade_level', event.target.value)}
                    options={GRADE_OPTIONS}
                    value={form.data.grade_level}
                />
                <Select
                    error={errors.teacher_id}
                    hint="Попередній викладач лишається в курсі асистентом."
                    label="Викладач"
                    onChange={(event) => form.setData('teacher_id', event.target.value)}
                    required
                    value={form.data.teacher_id}
                >
                    <option disabled value="">
                        Оберіть викладача
                    </option>
                    {teachers.map((teacher) => (
                        <option key={teacher.value} value={String(teacher.value)}>
                            {teacher.label}
                        </option>
                    ))}
                </Select>
                <Select
                    error={errors.status}
                    label="Стан"
                    onChange={(event) => form.setData('status', event.target.value)}
                    options={COURSE_STATUSES}
                    required
                    value={form.data.status}
                />
                <AdminFormWide>
                    <Textarea
                        error={errors.description}
                        label="Опис"
                        maxLength={5000}
                        onChange={(event) => form.setData('description', event.target.value)}
                        rows={5}
                        value={form.data.description}
                    />
                </AdminFormWide>
            </AdminForm>

            {isEdit && can.open && <OpenCourseCard course={course} />}

            {isDeleting && <DeleteCourseDialog course={course} onClose={() => setIsDeleting(false)} />}
        </AdminLayout>
    );
}

/** «Відкритий курс» (G17): окрема дія з власним правом, а не поле форми. */
function OpenCourseCard({ course }) {
    const [saving, setSaving] = useState(false);

    const toggle = () =>
        router.put(
            `/admin/courses/${course.id}/open`,
            { is_open: !course.is_open },
            { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
        );

    return (
        <Card as="section" aria-labelledby="open-course-title" className="admin-open-course">
            <h2 id="open-course-title">
                Відкритий курс{' '}
                <Badge dot tone={course.is_open ? 'success' : 'neutral'}>
                    {course.is_open ? 'Відкритий' : 'Звичайний'}
                </Badge>
            </h2>
            <p>
                {course.is_open
                    ? 'Курс є на сторінці «Навчання без оплати»: вступити може будь-який учень із підтвердженою поштою, без коду. Роботи з розгорнутими розвʼязками йдуть у спільну чергу перевірки.'
                    : 'У відкритий курс учень вступає сам, без коду й без оплати. Перш ніж відкривати, перевірте, що в завдань є дедлайни: графік — умова безкоштовного навчання.'}
            </p>
            <div>
                <Button loading={saving} onClick={toggle} variant={course.is_open ? 'secondary' : 'primary'}>
                    {course.is_open ? 'Закрити вступ без коду' : 'Зробити курс відкритим'}
                </Button>
            </div>
        </Card>
    );
}
