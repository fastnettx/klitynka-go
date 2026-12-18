import { useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { IconButton } from '@/components/IconButton/IconButton';
import { groupColor } from '@/constants/groups';
import { translateFormErrors } from '@/i18n/errors.uk';
import { plural } from '@/utils/plural';
import { ArchiveGroupDialog, EditGroupDialog, GROUP_FIELDS, GroupFields } from './GroupDialogs';
import { hiddenError, useCopy, useFocusFallback, visit } from './helpers';
import { StudentList } from './StudentList';

const EMPTY_GROUP = { name: '', color: 'blue' };

/**
 * Групи курсу з кодами для вступу. Асистент бачить лише свої групи й може
 * скопіювати код чи посилання й оновити код (`canRegenerate`); створювати,
 * змінювати, архівувати й видаляти групи може лише той, хто керує учнями.
 */
export function GroupsPanel({ canCreateAssignment = false, canManage, courseId, groups }) {
    const [openId, setOpenId] = useState(null);
    const [action, setAction] = useState(null);
    const headingRef = useRef(null);
    const { copyCode, copyLink } = useCopy();

    useFocusFallback(Boolean(action), headingRef);

    const active = groups.filter((group) => !group.is_archived);
    const archived = groups.filter((group) => group.is_archived);
    const closeAction = () => setAction(null);

    const renderCards = (items) => (
        <ul className="group-list">
            {items.map((group) => (
                <GroupCard
                    canCreateAssignment={canCreateAssignment}
                    canManage={canManage}
                    group={group}
                    isOpen={openId === group.id}
                    key={group.id}
                    onAction={(type) => setAction({ type, group })}
                    onCopyCode={copyCode}
                    onCopyLink={copyLink}
                    onToggle={() => setOpenId((current) => (current === group.id ? null : group.id))}
                    courseId={courseId}
                />
            ))}
        </ul>
    );

    return (
        <section aria-labelledby="groups-heading" className="course-section">
            <h2 className="visually-hidden" id="groups-heading" ref={headingRef} tabIndex={-1}>
                Групи курсу
            </h2>

            {active.length === 0 ? (
                <EmptyState title="Груп поки немає">
                    {canManage
                        ? 'Створіть групу — наприклад, «8-А» — і дайте учням її код. Вони приєднаються самі.'
                        : 'Викладач ще не доручив вам жодної групи.'}
                </EmptyState>
            ) : (
                <>
                    <p className="course-text">
                        {plural(active.length, 'група', 'групи', 'груп')}. Учень вводить код групи на екрані
                        «Приєднатися до курсу».
                    </p>
                    {renderCards(active)}
                </>
            )}

            {canManage && <NewGroupForm courseId={courseId} />}

            {archived.length > 0 && (
                <details className="group-archive">
                    <summary>Архів: {plural(archived.length, 'група', 'групи', 'груп')}</summary>
                    {renderCards(archived)}
                </details>
            )}

            {action?.type === 'edit' && <EditGroupDialog group={action.group} onClose={closeAction} />}

            {action?.type === 'archive' && (
                <ArchiveGroupDialog group={action.group} groups={groups} onClose={closeAction} />
            )}

            {action?.type === 'restore' && (
                <ConfirmDialog
                    confirmLabel="Повернути з архіву"
                    onCancel={closeAction}
                    onConfirm={() => visit('delete', `/groups/${action.group.id}/archive`).then(closeAction)}
                    title={`Повернути «${action.group.name}» з архіву?`}
                    tone="primary"
                >
                    Код групи знову запрацює. Учнів у групу доведеться перевести вручну.
                </ConfirmDialog>
            )}

            {action?.type === 'regenerate' && (
                <ConfirmDialog
                    confirmLabel="Оновити код"
                    onCancel={closeAction}
                    onConfirm={() => visit('post', `/groups/${action.group.id}/code`).then(closeAction)}
                    title={`Оновити код групи «${action.group.name}»?`}
                    tone="primary"
                >
                    Код {action.group.invite_code} одразу перестане працювати. Учні, які вже в групі, лишаються в ній.
                </ConfirmDialog>
            )}

            {action?.type === 'delete' && (
                <ConfirmDialog
                    confirmLabel="Видалити групу"
                    onCancel={closeAction}
                    onConfirm={() => visit('delete', `/groups/${action.group.id}`).then(closeAction)}
                    title={`Видалити групу «${action.group.name}»?`}
                >
                    Група порожня, тож нічого, крім неї, не зникне.
                </ConfirmDialog>
            )}
        </section>
    );
}

function GroupCard({
    canCreateAssignment,
    canManage,
    courseId,
    group,
    isOpen,
    onAction,
    onCopyCode,
    onCopyLink,
    onToggle,
}) {
    const count = group.students_count ?? 0;
    const students = group.students ?? [];

    return (
        <li className="group-card" style={{ '--group-color': groupColor(group.color) }}>
            <div className="group-card-head">
                <h3 className="group-name">
                    <span aria-hidden="true" className="group-dot" />
                    {group.name}
                </h3>
                {group.is_archived && <Badge>В архіві</Badge>}

                {canManage && (
                    <span className="group-actions">
                        <IconButton
                            icon="pencil"
                            label={`Змінити групу «${group.name}»`}
                            onClick={() => onAction('edit')}
                        />
                        {group.is_archived ? (
                            <Button onClick={() => onAction('restore')} size="sm">
                                Повернути
                            </Button>
                        ) : (
                            <IconButton
                                icon="archive"
                                label={`Перенести «${group.name}» в архів`}
                                onClick={() => onAction('archive')}
                            />
                        )}
                        {count === 0 && (
                            <IconButton
                                icon="trash"
                                label={`Видалити групу «${group.name}»`}
                                onClick={() => onAction('delete')}
                            />
                        )}
                    </span>
                )}
            </div>

            {!group.is_archived && group.invite_code && (
                <div className="group-code">
                    <span className="group-code-label">Код для вступу</span>
                    <code className="code-value">{group.invite_code}</code>
                    <span className="group-code-actions">
                        <IconButton
                            icon="copy"
                            label={`Скопіювати код групи «${group.name}»`}
                            onClick={() => onCopyCode(group.invite_code)}
                        />
                        <IconButton
                            icon="link"
                            label={`Скопіювати посилання для групи «${group.name}»`}
                            onClick={() => onCopyLink(group.invite_code)}
                        />
                        {group.canRegenerate && (
                            <IconButton
                                icon="refresh"
                                label={`Оновити код групи «${group.name}»`}
                                onClick={() => onAction('regenerate')}
                            />
                        )}
                    </span>
                </div>
            )}

            <div className="group-card-foot">
                <Button aria-expanded={isOpen} onClick={onToggle} size="sm" variant="ghost">
                    {isOpen ? 'Сховати учнів' : `Учні: ${count}`}
                </Button>
                {canCreateAssignment && !group.is_archived && (
                    <Button icon="plus" size="sm" to={`/courses/${courseId}/assignments/new?group=${group.id}`}>
                        Нове завдання для групи
                    </Button>
                )}
            </div>

            {isOpen &&
                (students.length === 0 ? (
                    <p className="group-empty">У групі поки немає учнів. Дайте їм код групи.</p>
                ) : (
                    <StudentList courseId={courseId} students={students} />
                ))}
        </li>
    );
}

function NewGroupForm({ courseId }) {
    const form = useForm(EMPTY_GROUP);
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, GROUP_FIELDS);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({ name: data.name.trim(), color: data.color }));
        form.post(`/courses/${courseId}/groups`, { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <>
            <form className="group-add" noValidate onSubmit={submit}>
                <GroupFields disabled={form.processing} errors={errors} form={form} />
                <Button icon="plus" loading={form.processing} loadingText="Створюємо…" type="submit" variant="primary">
                    Створити групу
                </Button>
            </form>
            {message && <Alert tone="error">{message}</Alert>}
        </>
    );
}
