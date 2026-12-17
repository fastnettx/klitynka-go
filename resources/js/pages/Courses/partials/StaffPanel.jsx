import { router, useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Avatar } from '@/components/Avatar/Avatar';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { Modal } from '@/components/Modal/Modal';
import { ENROLLMENT_ROLES } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { firstError, hiddenError, useFocusFallback, visit } from './helpers';

function accessLabel(member, groups) {
    const ids = member.group_ids ?? [];

    if (ids.length === 0) {
        return 'Усі групи й індивідуальні учні';
    }

    const names = groups.filter((group) => ids.includes(group.id)).map((group) => group.name);

    return `Групи: ${names.join(', ') || '—'}`;
}

/**
 * Викладач і асистенти курсу. Асистента додають за поштою; учні сюди не
 * додаються — вони вступають за кодом групи чи запрошенням.
 */
export function StaffPanel({ canManage, courseId, groups, members }) {
    const [editing, setEditing] = useState(null);
    const [toRemove, setToRemove] = useState(null);
    const headingRef = useRef(null);

    useFocusFallback(Boolean(editing || toRemove), headingRef);

    return (
        <section aria-labelledby="staff-heading" className="course-section">
            <h2 className="visually-hidden" id="staff-heading" ref={headingRef} tabIndex={-1}>
                Викладачі курсу
            </h2>

            <ul className="member-list">
                {members.map((member) => {
                    const isAssistant = member.role === 'assistant';

                    return (
                        <li className="member-row" key={member.id}>
                            <Avatar name={member.user?.name} src={member.user?.avatar_url} />

                            <span className="member-identity">
                                <strong>{member.user?.name}</strong>
                                <span>{member.user?.email}</span>
                                {isAssistant && <span>{accessLabel(member, groups)}</span>}
                            </span>

                            <Badge tone={isAssistant ? 'neutral' : 'accent'}>{ENROLLMENT_ROLES[member.role]}</Badge>

                            {canManage && isAssistant && (
                                <span className="member-controls">
                                    <Button onClick={() => setEditing(member)} size="sm">
                                        Доступ
                                    </Button>
                                    <IconButton
                                        icon="trash"
                                        label={`Вилучити ${member.user.name} з курсу`}
                                        onClick={() => setToRemove(member)}
                                    />
                                </span>
                            )}
                        </li>
                    );
                })}
            </ul>

            {canManage && <AddAssistantForm courseId={courseId} />}

            {editing && (
                <AssistantGroupsDialog
                    courseId={courseId}
                    groups={groups}
                    member={editing}
                    onClose={() => setEditing(null)}
                />
            )}

            {toRemove && (
                <ConfirmDialog
                    confirmLabel="Вилучити з курсу"
                    onCancel={() => setToRemove(null)}
                    onConfirm={() =>
                        visit('delete', `/courses/${courseId}/members/${toRemove.user.id}`).then(() =>
                            setToRemove(null),
                        )
                    }
                    title={`Вилучити ${toRemove.user.name} з курсу?`}
                >
                    Асистент більше не бачитиме цей курс. Додати його знову можна за поштою.
                </ConfirmDialog>
            )}
        </section>
    );
}

function AddAssistantForm({ courseId }) {
    const form = useForm({ email: '' });
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, ['email']);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({ email: data.email.trim() }));
        form.post(`/courses/${courseId}/members`, { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <>
            {message && <Alert tone="error">{message}</Alert>}
            <form className="member-add" noValidate onSubmit={submit}>
                <Input
                    error={errors.email}
                    hint="Асистентом може бути лише підтверджений викладач. Учні вступають за кодом групи."
                    label="Пошта асистента"
                    name="email"
                    onChange={(event) => {
                        form.setData('email', event.target.value);
                        form.clearErrors();
                    }}
                    placeholder="assistant@example.com"
                    type="email"
                    value={form.data.email}
                />
                <Button icon="plus" loading={form.processing} loadingText="Додаємо…" type="submit" variant="primary">
                    Додати асистента
                </Button>
            </form>
        </>
    );
}

/**
 * Обмеження асистента групами. Нічого не обрано — асистент бачить усі групи
 * й індивідуальних учнів.
 */
function AssistantGroupsDialog({ courseId, groups, member, onClose }) {
    const [selected, setSelected] = useState(() => new Set(member.group_ids ?? []));
    const [error, setError] = useState('');
    const [isSaving, setIsSaving] = useState(false);
    const options = groups.filter((group) => !group.is_archived || selected.has(group.id));

    const toggle = (id) =>
        setSelected((current) => {
            const next = new Set(current);

            if (next.has(id)) {
                next.delete(id);
            } else {
                next.add(id);
            }

            return next;
        });

    function submit(event) {
        event.preventDefault();
        setIsSaving(true);
        setError('');
        router.put(
            `/courses/${courseId}/members/${member.user.id}`,
            { study_group_ids: [...selected] },
            {
                preserveScroll: true,
                onSuccess: onClose,
                onError: (errors) => setError(firstError(errors)),
                onFinish: () => setIsSaving(false),
            },
        );
    }

    return (
        <Modal dismissible={!isSaving} onClose={onClose} size="sm" title={`Доступ: ${member.user.name}`}>
            <form className="form-stack" noValidate onSubmit={submit}>
                <p className="course-text">
                    Оберіть групи, з якими працює асистент. Якщо не обрати жодної, він бачитиме всі групи й
                    індивідуальних учнів.
                </p>

                {options.length === 0 ? (
                    <p className="course-text">У курсі ще немає груп.</p>
                ) : (
                    <fieldset className="checkbox-group">
                        <legend className="visually-hidden">Групи</legend>
                        {options.map((group) => (
                            <Checkbox
                                checked={selected.has(group.id)}
                                disabled={isSaving}
                                key={group.id}
                                label={group.is_archived ? `${group.name} (в архіві)` : group.name}
                                onChange={() => toggle(group.id)}
                            />
                        ))}
                    </fieldset>
                )}

                {error && <Alert tone="error">{error}</Alert>}

                <div className="form-actions">
                    <Button disabled={isSaving} onClick={onClose}>
                        Скасувати
                    </Button>
                    <Button loading={isSaving} loadingText="Зберігаємо…" type="submit" variant="primary">
                        Зберегти
                    </Button>
                </div>
            </form>
        </Modal>
    );
}
