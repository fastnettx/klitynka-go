import { router, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Avatar } from '@/components/Avatar/Avatar';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { IconButton } from '@/components/IconButton/IconButton';
import { NmtHistoryCard } from '@/components/NmtHistory/NmtHistory';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { StudentProgress } from '@/components/StudentProgress/StudentProgress';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDayMonth } from '@/utils/formatDate';
import { hiddenError, useFocusFallback, visit } from './partials/helpers';
import './Courses.css';

const INDIVIDUAL = '';

/** Викладачу клітинка веде на екран перевірки роботи, якщо робота є. */
const reviewLink = (cell) => (cell.submission_id ? `/review/${cell.submission_id}` : null);

/**
 * Учень курсу очима викладача: прогрес, група, переведення, нотатки, вилучення.
 * Асистент бачить шапку й прогрес; адміністратор переводить і вилучає, але
 * нотаток викладача не бачить (їх немає в props). `progress` — лише коли
 * сервер дозволяє його бачити (інакше null).
 */
export default function Student({ can = {}, course, groups = [], nmt = null, notes = [], progress = null, student }) {
    const [isRemoving, setIsRemoving] = useState(false);
    const { user } = student;
    const back = { label: `До курсу «${course.title}»`, to: `/courses/${course.id}` };

    return (
        <AppLayout title={user.name}>
            <div className="student-page">
                <PageHeader
                    actions={
                        can.message && (
                            <Button
                                icon="message"
                                onClick={() => router.post('/messages', { course_id: course.id, student_id: user.id })}
                            >
                                Написати учню
                            </Button>
                        )
                    }
                    back={back}
                    eyebrow={course.title}
                    title={user.name}
                >
                    <p className="student-meta">
                        <Avatar name={user.name} size="sm" src={user.avatar_url} />
                        <span>{user.email}</span>
                        <GroupBadge group={student.group} />
                        {student.joined_at && <span>У курсі з {formatDayMonth(student.joined_at)}</span>}
                    </p>
                </PageHeader>

                {progress && (
                    <section aria-labelledby="student-progress-heading" className="student-progress-section">
                        <h2 className="course-heading" id="student-progress-heading">
                            Прогрес
                        </h2>
                        <StudentProgress linkFor={reviewLink} progress={progress} />
                        <NmtHistoryCard attempts={nmt} />
                    </section>
                )}

                {can.manageStudents && (
                    <div className="student-sections">
                        <MoveCard
                            courseId={course.id}
                            groups={groups}
                            key={student.group?.id ?? 'individual'}
                            student={student}
                        />

                        {can.manageNotes && <NotesCard courseId={course.id} notes={notes} userId={user.id} />}

                        <Card as="section">
                            <div className="form-stack">
                                <h2 className="course-heading">Вилучення з курсу</h2>
                                <p className="course-text">
                                    Учень більше не бачитиме курс. Повернутися він зможе за новим кодом.
                                </p>
                                <div className="form-actions">
                                    <Button onClick={() => setIsRemoving(true)} variant="danger">
                                        Вилучити з курсу
                                    </Button>
                                </div>
                            </div>
                        </Card>
                    </div>
                )}
            </div>

            {isRemoving && (
                <ConfirmDialog
                    confirmLabel="Вилучити з курсу"
                    onCancel={() => setIsRemoving(false)}
                    // Успіх — сервер веде назад на сторінку курсу.
                    onConfirm={() => visit('delete', `/courses/${course.id}/members/${user.id}`)}
                    title={`Вилучити ${user.name} з курсу?`}
                >
                    Разом з учнем зникнуть і ваші нотатки про нього.
                </ConfirmDialog>
            )}
        </AppLayout>
    );
}

function MoveCard({ courseId, groups, student }) {
    const current = student.group ? String(student.group.id) : INDIVIDUAL;
    const form = useForm({ study_group_id: current });
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, ['study_group_id']);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({
            study_group_id: data.study_group_id === INDIVIDUAL ? null : Number(data.study_group_id),
        }));
        form.put(`/courses/${courseId}/students/${student.user.id}/group`, { preserveScroll: true });
    }

    return (
        <Card as="section">
            <form className="form-stack" noValidate onSubmit={submit}>
                <h2 className="course-heading">Група</h2>

                <div className="student-move">
                    <Select
                        disabled={form.processing}
                        error={errors.study_group_id}
                        label="Де навчається учень"
                        name="study_group_id"
                        onChange={(event) => {
                            form.setData('study_group_id', event.target.value);
                            form.clearErrors();
                        }}
                        options={[
                            { value: INDIVIDUAL, label: 'Індивідуально' },
                            ...groups.map((group) => ({ value: String(group.id), label: `Група «${group.name}»` })),
                        ]}
                        value={form.data.study_group_id}
                    />
                    <Button
                        disabled={form.data.study_group_id === current}
                        loading={form.processing}
                        loadingText="Переводимо…"
                        type="submit"
                        variant="primary"
                    >
                        Перевести
                    </Button>
                </div>

                {message && <Alert tone="error">{message}</Alert>}
            </form>
        </Card>
    );
}

function NotesCard({ courseId, notes, userId }) {
    const form = useForm({ body: '' });
    const [toDelete, setToDelete] = useState(null);
    const headingRef = useRef(null);
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, ['body']);

    useFocusFallback(Boolean(toDelete), headingRef);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({ body: data.body.trim() }));
        form.post(`/courses/${courseId}/students/${userId}/notes`, {
            preserveScroll: true,
            onSuccess: () => form.reset(),
        });
    }

    return (
        <Card as="section">
            <div className="form-stack">
                <h2 className="course-heading" ref={headingRef} tabIndex={-1}>
                    Нотатки
                </h2>
                <p className="course-text">Бачите лише ви. Учень і асистенти нотаток не бачать.</p>

                <form className="form-stack" noValidate onSubmit={submit}>
                    <Textarea
                        disabled={form.processing}
                        error={errors.body}
                        label="Нова нотатка"
                        maxLength={2000}
                        name="body"
                        onChange={(event) => {
                            form.setData('body', event.target.value);
                            form.clearErrors();
                        }}
                        placeholder="Що помітили на занятті?"
                        rows={3}
                        value={form.data.body}
                    />
                    {message && <Alert tone="error">{message}</Alert>}
                    <div className="form-actions">
                        <Button loading={form.processing} loadingText="Зберігаємо…" type="submit" variant="primary">
                            Додати нотатку
                        </Button>
                    </div>
                </form>

                {notes.length === 0 ? (
                    <p className="course-text">Нотаток поки немає.</p>
                ) : (
                    <ul className="note-list">
                        {notes.map((note) => (
                            <li className="note-row" key={note.id}>
                                <span className="note-meta">
                                    {formatDayMonth(note.created_at)}
                                    {note.author && !note.mine && ` · ${note.author.name}`}
                                </span>
                                <p className="note-body">{note.body}</p>
                                {note.mine && (
                                    <IconButton
                                        className="note-delete"
                                        icon="trash"
                                        label={`Видалити нотатку від ${formatDayMonth(note.created_at)}`}
                                        onClick={() => setToDelete(note)}
                                        size="sm"
                                    />
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </div>

            {toDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити нотатку"
                    onCancel={() => setToDelete(null)}
                    onConfirm={() => visit('delete', `/student-notes/${toDelete.id}`).then(() => setToDelete(null))}
                    title="Видалити нотатку?"
                >
                    Відновити її не вийде.
                </ConfirmDialog>
            )}
        </Card>
    );
}
