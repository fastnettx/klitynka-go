import { router, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { useToast } from '@/components/Toast/toastContext';
import { AssignmentList } from './AssignmentList';
import { FALLBACK_MESSAGE, translateFormErrors } from '@/i18n/errors.uk';
import { firstError, useFocusFallback, visit } from './helpers';

const EMPTY_TITLE = 'Введіть назву теми.';
const NO_TOPIC = 'none';

function groupByTopic(assignments) {
    const groups = new Map();

    for (const assignment of assignments ?? []) {
        const key = assignment.topic_id ?? NO_TOPIC;

        groups.set(key, [...(groups.get(key) ?? []), assignment]);
    }

    return groups;
}

/**
 * Теми курсу по порядку. Хто керує темами, той додає, перейменовує, міняє
 * порядок і видаляє; решта бачить лише список.
 *
 * Персонал бачить під кожною темою її завдання (`assignments`; null — завдань
 * не показуємо) і створює нові — з теми одразу з цією темою.
 */
export function TopicsPanel({ assignments = null, canManage, courseId, topics }) {
    const toast = useToast();
    // Оптимістичний порядок (id тем), поки сервер не прислав новий список.
    const [order, setOrder] = useState(null);
    const [shownTopics, setShownTopics] = useState(topics);
    const [editing, setEditing] = useState(null);
    const [renameError, setRenameError] = useState('');
    const [isRenaming, setIsRenaming] = useState(false);
    const [toDelete, setToDelete] = useState(null);
    // Після перейменування фокус повертається на олівець цієї теми.
    const focusRenameRef = useRef(null);
    // Поки сервер зберігає одне переміщення, наступні натискання ігноруються:
    // інакше відповіді прийдуть не по черзі й покажуть старий порядок.
    // Кнопки не вимикаємо, щоб фокус клавіатури лишався на стрілці.
    const isMovingRef = useRef(false);
    const headingRef = useRef(null);
    const listRef = useRef(null);

    useFocusFallback(Boolean(toDelete), headingRef);

    // Свіжий список від сервера скасовує оптимістичний порядок.
    if (shownTopics !== topics) {
        setShownTopics(topics);
        setOrder(null);
    }

    const byId = new Map(topics.map((topic) => [topic.id, topic]));
    const byTopic = groupByTopic(assignments);
    const withoutTopic = byTopic.get(NO_TOPIC) ?? [];
    const newAssignmentPath = `/courses/${courseId}/assignments/new`;
    const list = order ? order.map((id) => byId.get(id)).filter(Boolean) : topics;

    useEffect(() => {
        if (editing === null && focusRenameRef.current !== null) {
            listRef.current?.querySelector(`[data-rename="${focusRenameRef.current}"]`)?.focus();
            focusRenameRef.current = null;
        }
    }, [editing]);

    function move(index, direction) {
        if (isMovingRef.current) {
            return;
        }

        const previous = list.map((topic) => topic.id);
        const next = [...previous];
        const target = index + direction;

        [next[index], next[target]] = [next[target], next[index]];
        isMovingRef.current = true;
        setOrder(next);

        router.put(
            `/courses/${courseId}/topic-order`,
            { topic_ids: next },
            {
                preserveScroll: true,
                onError: (errors) => {
                    setOrder(previous);
                    toast.error(firstError(errors) || FALLBACK_MESSAGE);
                },
                onFinish: () => {
                    isMovingRef.current = false;
                },
            },
        );
    }

    function closeRename(topicId) {
        setEditing(null);
        setRenameError('');
        focusRenameRef.current = topicId;
    }

    function rename(event, topic) {
        event.preventDefault();

        const title = editing.title.trim();

        if (!title) {
            setRenameError(EMPTY_TITLE);
            return;
        }

        if (title === topic.title) {
            closeRename(topic.id);
            return;
        }

        setIsRenaming(true);
        setRenameError('');
        router.put(
            `/topics/${topic.id}`,
            { title, description: topic.description ?? null },
            {
                preserveScroll: true,
                onSuccess: () => closeRename(topic.id),
                onError: (errors) => setRenameError(firstError(errors)),
                onFinish: () => setIsRenaming(false),
            },
        );
    }

    return (
        <section aria-labelledby="topics-heading" className="course-section">
            <h2 className="visually-hidden" id="topics-heading" ref={headingRef} tabIndex={-1}>
                Теми курсу
            </h2>

            {assignments && (
                <div className="overview-actions">
                    <Button icon="plus" to={newAssignmentPath} variant="primary">
                        Нове завдання
                    </Button>
                </div>
            )}

            {list.length === 0 ? (
                <EmptyState title="Тем поки немає">
                    {canManage
                        ? 'Додайте першу тему — наприклад, «Лінійні рівняння». Під темами зʼявляться завдання.'
                        : 'Викладач ще не додав тем до цього курсу.'}
                </EmptyState>
            ) : (
                <ol className="topic-list" ref={listRef}>
                    {list.map((topic, index) => {
                        const isEditing = editing?.id === topic.id;

                        return (
                            <li className="topic-row" key={topic.id}>
                                <span aria-hidden="true" className="topic-number">
                                    {index + 1}
                                </span>

                                {isEditing ? (
                                    <form className="topic-edit" noValidate onSubmit={(event) => rename(event, topic)}>
                                        <Input
                                            autoFocus
                                            disabled={isRenaming}
                                            error={renameError}
                                            hideLabel
                                            label={`Нова назва теми «${topic.title}»`}
                                            maxLength={255}
                                            onChange={(event) => {
                                                setEditing({ ...editing, title: event.target.value });
                                                setRenameError('');
                                            }}
                                            onKeyDown={(event) => {
                                                if (event.key === 'Escape') {
                                                    event.stopPropagation();
                                                    closeRename(topic.id);
                                                }
                                            }}
                                            value={editing.title}
                                        />
                                        <div className="topic-edit-actions">
                                            <Button
                                                loading={isRenaming}
                                                loadingText="Зберігаємо…"
                                                size="sm"
                                                type="submit"
                                                variant="primary"
                                            >
                                                Зберегти
                                            </Button>
                                            <Button
                                                disabled={isRenaming}
                                                onClick={() => closeRename(topic.id)}
                                                size="sm"
                                            >
                                                Скасувати
                                            </Button>
                                        </div>
                                    </form>
                                ) : (
                                    <span className="topic-title">{topic.title}</span>
                                )}

                                {canManage && !isEditing && (
                                    <span className="topic-actions">
                                        <IconButton
                                            disabled={index === 0}
                                            icon="arrowUp"
                                            label={`Підняти тему «${topic.title}» вище`}
                                            onClick={() => move(index, -1)}
                                        />
                                        <IconButton
                                            disabled={index === list.length - 1}
                                            icon="arrowDown"
                                            label={`Опустити тему «${topic.title}» нижче`}
                                            onClick={() => move(index, 1)}
                                        />
                                        {assignments && (
                                            <IconButton
                                                icon="plus"
                                                label={`Нове завдання в темі «${topic.title}»`}
                                                onClick={() => router.visit(`${newAssignmentPath}?topic=${topic.id}`)}
                                            />
                                        )}
                                        <IconButton
                                            data-rename={topic.id}
                                            icon="pencil"
                                            label={`Перейменувати тему «${topic.title}»`}
                                            onClick={() => {
                                                setEditing({ id: topic.id, title: topic.title });
                                                setRenameError('');
                                            }}
                                        />
                                        <IconButton
                                            icon="trash"
                                            label={`Видалити тему «${topic.title}»`}
                                            onClick={() => setToDelete(topic)}
                                        />
                                    </span>
                                )}

                                {byTopic.has(topic.id) && (
                                    <AssignmentList
                                        assignments={byTopic.get(topic.id)}
                                        className="topic-assignments"
                                        courseId={courseId}
                                    />
                                )}
                            </li>
                        );
                    })}
                </ol>
            )}

            {withoutTopic.length > 0 && (
                <section aria-labelledby="no-topic-heading" className="no-topic">
                    <h3 className="no-topic-heading" id="no-topic-heading">
                        Без теми
                    </h3>
                    <AssignmentList assignments={withoutTopic} courseId={courseId} />
                </section>
            )}

            {canManage && <NewTopicForm courseId={courseId} />}

            {toDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити тему"
                    onCancel={() => setToDelete(null)}
                    onConfirm={() => visit('delete', `/topics/${toDelete.id}`).then(() => setToDelete(null))}
                    title={`Видалити тему «${toDelete.title}»?`}
                >
                    Тему буде видалено з курсу. Інші теми зсунуться вгору.
                </ConfirmDialog>
            )}
        </section>
    );
}

function NewTopicForm({ courseId }) {
    const form = useForm({ title: '' });
    const [clientError, setClientError] = useState('');
    const errors = translateFormErrors(form.errors);
    const error = clientError || errors.title || errors.description || errors.course || '';

    function submit(event) {
        event.preventDefault();

        if (!form.data.title.trim()) {
            setClientError(EMPTY_TITLE);
            return;
        }

        form.transform((data) => ({ title: data.title.trim(), description: null }));
        form.post(`/courses/${courseId}/topics`, { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <form className="topic-add" noValidate onSubmit={submit}>
            <Input
                error={error}
                label="Нова тема"
                maxLength={255}
                name="title"
                onChange={(event) => {
                    form.setData('title', event.target.value);
                    form.clearErrors();
                    setClientError('');
                }}
                placeholder="Наприклад: Квадратні корені"
                value={form.data.title}
            />
            <Button icon="plus" loading={form.processing} loadingText="Додаємо…" type="submit" variant="primary">
                Додати тему
            </Button>
        </form>
    );
}
