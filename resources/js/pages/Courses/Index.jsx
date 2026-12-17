import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { Modal } from '@/components/Modal/Modal';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { courseColor, courseSubtitle } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { plural } from '@/utils/plural';
import { COURSE_FIELDS, CourseFields, EMPTY_COURSE_FORM, formToPayload } from './partials/CourseFields';
import { hiddenError } from './partials/helpers';
import './Courses.css';

/**
 * Список курсів. Викладач і адміністратор бачать «Курси» з кнопкою створення,
 * учень — «Мої курси» з кнопкою вступу за кодом. Дані й права — з props.
 */
export default function Index({ canCreate = false, canJoin = false, courses }) {
    const [isCreating, setIsCreating] = useState(false);
    const list = courses?.data ?? [];
    const title = canCreate ? 'Курси' : 'Мої курси';

    const joinButton = canJoin && (
        <Button icon="plus" to="/join" variant={canCreate ? 'secondary' : 'primary'}>
            Приєднатися до курсу
        </Button>
    );
    const createButton = canCreate && (
        <Button icon="plus" onClick={() => setIsCreating(true)} variant="primary">
            Новий курс
        </Button>
    );

    return (
        <AppLayout title={title}>
            <div className="courses-page">
                <PageHeader
                    actions={
                        (joinButton || createButton) && (
                            <>
                                {joinButton}
                                {createButton}
                            </>
                        )
                    }
                    eyebrow="Навчання"
                    title={title}
                />

                {list.length === 0 ? (
                    <EmptyState
                        action={
                            canCreate ? (
                                <Button icon="plus" onClick={() => setIsCreating(true)} variant="primary">
                                    Створити курс
                                </Button>
                            ) : (
                                canJoin && (
                                    <Button to="/join" variant="primary">
                                        Ввести код курсу
                                    </Button>
                                )
                            )
                        }
                        title={canCreate ? 'Почніть з першого курсу' : 'Курсів поки немає'}
                    >
                        {canCreate
                            ? 'Створіть курс — наприклад, «Алгебра 8 клас», — і додайте до нього теми.'
                            : 'Попросіть у викладача код курсу й введіть його — курс зʼявиться тут.'}
                    </EmptyState>
                ) : (
                    <ul className="course-grid">
                        {list.map((course) => (
                            <li key={course.id}>
                                <CourseTile course={course} />
                            </li>
                        ))}
                    </ul>
                )}

                {courses?.last_page > 1 && (
                    <nav aria-label="Сторінки" className="pager">
                        <Button disabled={courses.current_page <= 1} to={`/courses?page=${courses.current_page - 1}`}>
                            Назад
                        </Button>
                        <span>
                            Сторінка {courses.current_page} з {courses.last_page} · всього {courses.total}
                        </span>
                        <Button
                            disabled={courses.current_page >= courses.last_page}
                            to={`/courses?page=${courses.current_page + 1}`}
                        >
                            Далі
                        </Button>
                    </nav>
                )}
            </div>

            {isCreating && <CreateCourseDialog onClose={() => setIsCreating(false)} />}
        </AppLayout>
    );
}

function CourseTile({ course }) {
    const isStudent = course.my_role === 'student';

    return (
        <Card className="course-card" interactive padding="none">
            <Link
                className="course-card-link"
                href={`/courses/${course.id}`}
                style={{ '--course-color': courseColor(course) }}
            >
                <span className="course-card-top">
                    <Badge color={courseColor(course)} dot>
                        {courseSubtitle(course)}
                    </Badge>
                    {isStudent && <GroupBadge group={course.my_group} />}
                    {course.status === 'archived' && <Badge>В архіві</Badge>}
                </span>

                <strong className="course-card-title">{course.title}</strong>

                <span className="course-card-meta">
                    {isStudent ? (
                        <span>Викладач: {course.teacher?.name}</span>
                    ) : (
                        <>
                            <span>{plural(course.students_count ?? 0, 'учень', 'учні', 'учнів')}</span>
                            <span>{plural(course.topics_count ?? 0, 'тема', 'теми', 'тем')}</span>
                        </>
                    )}
                </span>
            </Link>
        </Card>
    );
}

/** Новий курс: після створення сервер веде на сторінку курсу. */
function CreateCourseDialog({ onClose }) {
    const form = useForm(EMPTY_COURSE_FORM);
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, COURSE_FIELDS);

    function submit(event) {
        event.preventDefault();
        form.transform(formToPayload);
        form.post('/courses', { onSuccess: onClose });
    }

    return (
        <Modal dismissible={!form.processing} onClose={onClose} title="Новий курс">
            <form className="form-stack" noValidate onSubmit={submit}>
                <CourseFields disabled={form.processing} errors={errors} form={form} />

                {message && <Alert tone="error">{message}</Alert>}

                <div className="form-actions">
                    <Button disabled={form.processing} onClick={onClose}>
                        Скасувати
                    </Button>
                    <Button loading={form.processing} loadingText="Створюємо…" type="submit" variant="primary">
                        Створити курс
                    </Button>
                </div>
            </form>
        </Modal>
    );
}
