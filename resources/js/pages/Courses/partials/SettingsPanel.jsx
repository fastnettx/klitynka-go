import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { translateFormErrors } from '@/i18n/errors.uk';
import { COURSE_FIELDS, CourseFields, courseToForm, formToPayload } from './CourseFields';
import { GradingScaleCard } from './GradingScaleCard';
import { firstError, hiddenError, visit } from './helpers';

/**
 * Налаштування курсу: поля, шкала оцінок, архівування й видалення. Видалити можна
 * лише курс в архіві — це пауза, за яку встигаєш передумати.
 */
export function SettingsPanel({ can, course, gradingScale = null }) {
    const [isArchiving, setIsArchiving] = useState(false);
    const [archiveError, setArchiveError] = useState('');
    const [isConfirmingDelete, setIsConfirmingDelete] = useState(false);
    const isArchived = course.status === 'archived';

    function toggleArchive() {
        setIsArchiving(true);
        setArchiveError('');
        router.put(
            `/courses/${course.id}/status`,
            { status: isArchived ? 'active' : 'archived' },
            {
                preserveScroll: true,
                onError: (errors) => setArchiveError(firstError(errors)),
                onFinish: () => setIsArchiving(false),
            },
        );
    }

    return (
        <div className="course-section course-settings">
            {can.update && <AboutCard course={course} />}

            {can.manageGradingScale && gradingScale && (
                <GradingScaleCard courseId={course.id} isArchived={isArchived} scale={gradingScale} />
            )}

            {can.archive && (
                <Card as="section">
                    <div className="form-stack">
                        <h2 className="course-heading">{isArchived ? 'Курс в архіві' : 'Архівування'}</h2>
                        <p className="course-text">
                            {isArchived
                                ? 'Навчання за цим курсом завершено. Поверніть його з архіву, якщо знову знадобиться.'
                                : 'Архівуйте курс, коли навчання закінчилося. Його можна повернути будь-коли.'}
                        </p>

                        {archiveError && <Alert tone="error">{archiveError}</Alert>}

                        <div className="form-actions">
                            <Button loading={isArchiving} loadingText="Зачекайте…" onClick={toggleArchive}>
                                {isArchived ? 'Повернути з архіву' : 'Перенести в архів'}
                            </Button>
                        </div>
                    </div>
                </Card>
            )}

            {can.delete && (
                <Card as="section">
                    <div className="form-stack">
                        <h2 className="course-heading">Видалення</h2>
                        <p className="course-text">
                            {isArchived
                                ? 'Разом із курсом зникнуть теми й записи учнів. Скасувати це не можна.'
                                : 'Видалити можна лише курс в архіві. Спершу перенесіть його в архів.'}
                        </p>

                        <div className="form-actions">
                            <Button disabled={!isArchived} onClick={() => setIsConfirmingDelete(true)} variant="danger">
                                Видалити курс
                            </Button>
                        </div>
                    </div>
                </Card>
            )}

            {isConfirmingDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити курс"
                    onCancel={() => setIsConfirmingDelete(false)}
                    // Успіх — сервер веде на /courses, тож закривати діалог не треба.
                    onConfirm={() => visit('delete', `/courses/${course.id}`)}
                    title={`Видалити курс «${course.title}»?`}
                >
                    Теми й записи учнів буде видалено назавжди.
                </ConfirmDialog>
            )}
        </div>
    );
}

function AboutCard({ course }) {
    const form = useForm(courseToForm(course));
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, COURSE_FIELDS);

    function submit(event) {
        event.preventDefault();
        form.transform(formToPayload);
        form.put(`/courses/${course.id}`, { preserveScroll: true });
    }

    return (
        <Card as="section">
            <form className="form-stack" noValidate onSubmit={submit}>
                <h2 className="course-heading">Про курс</h2>

                <CourseFields disabled={form.processing} errors={errors} form={form} />

                {message && <Alert tone="error">{message}</Alert>}

                <div className="form-actions">
                    <Button loading={form.processing} loadingText="Зберігаємо…" type="submit" variant="primary">
                        Зберегти зміни
                    </Button>
                </div>
            </form>
        </Card>
    );
}
