import { router } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { ASSIGNMENT_KINDS, ASSIGNMENT_LIMITS, SHOW_ANSWERS_OPTIONS } from '@/constants/assignments';
import { formatDeadline } from '@/utils/formatDate';
import { FALLBACK_MESSAGE, translateFormErrors } from '@/i18n/errors.uk';
import { firstError, visit } from '@/utils/inertiaVisit';
import { plural } from '@/utils/plural';
import { ASSIGNMENT_FIELDS, EMPTY_TARGETS, formToPayload, recipientsText } from './assignmentPayload';
import { ProblemPickerDialog } from './ProblemPickerDialog';
import { ProblemsField } from './ProblemsField';
import { RecipientsField } from './RecipientsField';

const ATTEMPT_OPTIONS = Array.from({ length: ASSIGNMENT_LIMITS.attempts }, (_, index) => ({
    value: String(index + 1),
    label: plural(index + 1, 'спроба', 'спроби', 'спроб'),
}));

function withoutKeys(errors, prefixes) {
    return Object.fromEntries(
        Object.entries(errors).filter(
            ([key]) => !prefixes.some((prefix) => key === prefix || key.startsWith(`${prefix}.`)),
        ),
    );
}

const sameIds = (left, right) => left.length === right.length && left.every((id) => right.includes(id));

function addsRecipients(targets, issued) {
    return (
        (targets.course && !issued.course) ||
        !sameIds(targets.group_ids, issued.group_ids) ||
        !sameIds(targets.student_ids, issued.student_ids)
    );
}

/**
 * Форма завдання. Чернетку можна міняти як завгодно; після видачі задачі,
 * бали, тип, спроби й показ відповідей заморожені, а отримувачів можна лише
 * додати. Видача спершу зберігає форму, потім показує, кому дійде завдання.
 * Повідомлення про успіх (флеш `toast`) ставить сервер.
 */
export function AssignmentForm({
    assignment,
    canIssueToAnyone,
    courseId,
    groups,
    initialForm,
    onLoadProblems,
    openPublish,
    students,
    topics,
}) {
    const [form, setForm] = useState(initialForm);
    const [errors, setErrors] = useState({});
    const [message, setMessage] = useState('');
    const [isSaving, setIsSaving] = useState(false);
    const [isPickerOpen, setIsPickerOpen] = useState(false);
    const [confirm, setConfirm] = useState(null);
    const [publishSeen, setPublishSeen] = useState(false);
    const status = assignment?.status ?? 'draft';
    const isDraft = status === 'draft';
    const isClosed = status === 'closed';
    const issued = isDraft ? EMPTY_TARGETS : assignment.targets;

    // Форму зберегли кнопкою «Видати» — сервер відкрив збережену чернетку з
    // `?publish=1`, і підтвердження показуємо одразу (сам параметр прибирає сторінка).
    if (openPublish !== publishSeen) {
        setPublishSeen(openPublish);

        if (openPublish && isDraft && assignment) {
            setConfirm('publish');
        }
    }

    const setField = (name, value, errorKeys = [name]) => {
        setForm((current) => ({ ...current, [name]: value }));
        setErrors((current) => withoutKeys(current, errorKeys));
        setMessage('');
    };

    const handleChange = (event) => setField(event.target.name, event.target.value);

    const showErrors = (serverErrors) => {
        setErrors(translateFormErrors(serverErrors));
        setMessage(firstError(serverErrors) || FALLBACK_MESSAGE);
    };

    // Нова чернетка — POST у курс, наявна — PUT. Сервер відповідає редиректом:
    // нова відкривається за своєю адресою, `intent: 'publish'` — з `?publish=1`.
    const save = (intent) => {
        const payload = intent ? { ...formToPayload(form), intent } : formToPayload(form);
        const options = {
            preserveScroll: true,
            onStart: () => {
                setIsSaving(true);
                setErrors({});
                setMessage('');
            },
            onError: showErrors,
            onFinish: () => setIsSaving(false),
        };

        if (assignment) {
            router.put(`/assignments/${assignment.id}`, payload, options);
        } else {
            router.post(`/courses/${courseId}/assignments`, payload, options);
        }
    };

    const handleSubmit = (event) => {
        event.preventDefault();
        save();
    };

    const handlePublishClick = () => {
        // Без задач сервер однаково відмовить — кажемо одразу, не зберігаючи.
        if (form.items.length === 0) {
            setErrors({ problems: 'Додайте хоча б одну задачу.' });
            setMessage('Додайте хоча б одну задачу.');

            return;
        }

        save('publish');
    };

    // Помилка видачі (нема кому видати, дедлайн минув) стає біля свого поля, а діалог закривається.
    const handlePublish = () =>
        new Promise((resolve) => {
            router.post(
                `/assignments/${assignment.id}/publish`,
                {},
                {
                    preserveScroll: true,
                    onError: (serverErrors) => {
                        showErrors(serverErrors);
                        setConfirm(null);
                    },
                    onFinish: () => resolve(),
                },
            );
        });

    const addProblems = (problems) => {
        setField(
            'items',
            [
                ...form.items,
                ...problems.map((problem) => ({
                    problem_id: problem.id,
                    points: String(problem.default_points ?? 1),
                    problem,
                })),
            ],
            ['problems'],
        );
        setIsPickerOpen(false);
    };

    const fieldError = (name) => errors[name];
    const hasFieldErrors =
        ASSIGNMENT_FIELDS.some((field) => Boolean(errors[field])) ||
        Object.keys(errors).some((key) => key.startsWith('problems.'));
    const topicOptions = [
        { value: '', label: 'Без теми' },
        ...topics.map((topic) => ({ value: String(topic.id), label: topic.title })),
    ];
    const frozenHint = isDraft ? undefined : 'Після видачі не змінюється.';
    const willAddRecipients = !isDraft && !isClosed && addsRecipients(form.targets, issued);

    return (
        <form className="assignment-form" noValidate onSubmit={handleSubmit}>
            <Card as="section" aria-labelledby="assignment-main-heading">
                <div className="form-stack">
                    <h2 className="assignment-heading" id="assignment-main-heading">
                        Основне
                    </h2>

                    <Input
                        disabled={isSaving}
                        error={fieldError('title')}
                        label="Назва"
                        maxLength={ASSIGNMENT_LIMITS.title}
                        name="title"
                        onChange={handleChange}
                        placeholder="Наприклад: Дроби, домашня робота 3"
                        value={form.title}
                    />

                    <Textarea
                        disabled={isSaving}
                        error={fieldError('instructions')}
                        hint="Необовʼязково. Що зробити, як оформити, на що звернути увагу."
                        label="Пояснення для учнів"
                        maxLength={ASSIGNMENT_LIMITS.instructions}
                        name="instructions"
                        onChange={handleChange}
                        rows={3}
                        value={form.instructions}
                    />

                    <div className="assignment-grid">
                        <Select
                            disabled={isSaving}
                            error={fieldError('topic_id')}
                            label="Тема"
                            name="topic_id"
                            onChange={handleChange}
                            options={topicOptions}
                            value={form.topic_id}
                        />
                        <Select
                            disabled={isSaving || !isDraft}
                            error={fieldError('kind')}
                            hint={frozenHint}
                            label="Тип"
                            name="kind"
                            onChange={handleChange}
                            options={ASSIGNMENT_KINDS}
                            value={form.kind}
                        />
                        <Input
                            disabled={isSaving}
                            error={fieldError('due_at')}
                            hint="Необовʼязково. Час — ваш місцевий."
                            label="Дедлайн"
                            name="due_at"
                            onChange={handleChange}
                            type="datetime-local"
                            value={form.due_at}
                        />
                        <Select
                            disabled={isSaving || !isDraft}
                            error={fieldError('attempts_limit')}
                            hint={frozenHint}
                            label="Спроби"
                            name="attempts_limit"
                            onChange={handleChange}
                            options={ATTEMPT_OPTIONS}
                            value={form.attempts_limit}
                        />
                        <Select
                            disabled={isSaving || !isDraft}
                            error={fieldError('show_answers_after')}
                            hint={frozenHint}
                            label="Показати правильні відповіді"
                            name="show_answers_after"
                            onChange={handleChange}
                            options={SHOW_ANSWERS_OPTIONS}
                            value={form.show_answers_after}
                        />
                    </div>

                    <Checkbox
                        checked={form.allow_late}
                        disabled={isSaving}
                        hint="Здача після дедлайну приймається й позначається як запізнена."
                        label="Приймати після дедлайну"
                        onChange={(event) => setField('allow_late', event.target.checked)}
                    />
                </div>
            </Card>

            <Card as="section" aria-labelledby="assignment-problems-heading">
                <div className="form-stack">
                    <h2 className="assignment-heading" id="assignment-problems-heading">
                        Задачі
                    </h2>

                    <ProblemsField
                        disabled={isSaving}
                        errors={errors}
                        items={form.items}
                        locked={!isDraft}
                        onAdd={() => setIsPickerOpen(true)}
                        onChange={(items) => setField('items', items, ['problems'])}
                    />
                </div>
            </Card>

            <Card as="section" aria-labelledby="assignment-recipients-heading">
                <div className="form-stack">
                    <h2 className="assignment-heading" id="assignment-recipients-heading">
                        Кому видати
                    </h2>

                    {!isDraft && assignment.recipients && (
                        <p className="assignment-recipients-summary">
                            {recipientsText(assignment.recipients, { issued: true })}.
                        </p>
                    )}

                    <RecipientsField
                        canIssueToAnyone={canIssueToAnyone}
                        disabled={isSaving}
                        errors={errors}
                        groups={groups}
                        issued={issued}
                        onChange={(targets) => setField('targets', targets, ['targets'])}
                        readOnly={isClosed}
                        students={students}
                        targets={form.targets}
                    />

                    {willAddRecipients && <Alert>Нові отримувачі отримають завдання одразу після збереження.</Alert>}
                    {isClosed && <p className="field-hint">Завдання закрите — нових отримувачів додати не можна.</p>}
                </div>
            </Card>

            {message && <Alert tone="error">{hasFieldErrors ? 'Перевірте поля, позначені червоним.' : message}</Alert>}

            <div className="assignment-actions">
                {isDraft && assignment && (
                    <Button
                        className="assignment-actions-start"
                        disabled={isSaving}
                        onClick={() => setConfirm('delete')}
                        variant="ghost"
                    >
                        Видалити чернетку
                    </Button>
                )}
                {status === 'published' && (
                    <Button
                        className="assignment-actions-start"
                        disabled={isSaving}
                        onClick={() => setConfirm('close')}
                    >
                        Закрити завдання
                    </Button>
                )}

                {isDraft ? (
                    <>
                        <Button disabled={isSaving} type="submit">
                            Зберегти чернетку
                        </Button>
                        <Button
                            icon="check"
                            loading={isSaving}
                            loadingText="Зберігаємо…"
                            onClick={handlePublishClick}
                            variant="primary"
                        >
                            Видати завдання
                        </Button>
                    </>
                ) : (
                    <Button loading={isSaving} loadingText="Зберігаємо…" type="submit" variant="primary">
                        Зберегти зміни
                    </Button>
                )}
            </div>

            {isPickerOpen && (
                <ProblemPickerDialog
                    addedIds={form.items.map((item) => item.problem_id)}
                    limit={ASSIGNMENT_LIMITS.problems}
                    onAdd={addProblems}
                    onClose={() => setIsPickerOpen(false)}
                    onLoad={onLoadProblems}
                />
            )}

            {confirm === 'publish' && assignment && (
                <ConfirmDialog
                    confirmLabel="Видати завдання"
                    onCancel={() => setConfirm(null)}
                    onConfirm={handlePublish}
                    title={`Видати «${assignment.title}»?`}
                    tone="primary"
                >
                    <p className="assignment-confirm-lead">{recipientsText(assignment.recipients)}.</p>
                    <p>
                        {plural(assignment.problems.length, 'задача', 'задачі', 'задач')}, разом{' '}
                        {plural(assignment.max_score, 'бал', 'бали', 'балів')}.
                        {assignment.due_at ? ` Дедлайн — ${formatDeadline(assignment.due_at)}.` : ' Без дедлайну.'}
                    </p>
                    <p className="field-hint">Після видачі задачі, бали й налаштування спроб змінити не можна.</p>
                </ConfirmDialog>
            )}

            {confirm === 'close' && (
                <ConfirmDialog
                    confirmLabel="Закрити завдання"
                    onCancel={() => setConfirm(null)}
                    onConfirm={() => visit('post', `/assignments/${assignment.id}/close`).then(() => setConfirm(null))}
                    title={`Закрити «${assignment.title}»?`}
                >
                    Учні, які ще не здали, більше не зможуть здати це завдання. Відкрити його знову не можна.
                </ConfirmDialog>
            )}

            {confirm === 'delete' && (
                <ConfirmDialog
                    confirmLabel="Видалити чернетку"
                    onCancel={() => setConfirm(null)}
                    onConfirm={() => visit('delete', `/assignments/${assignment.id}`)}
                    title={`Видалити «${assignment.title}»?`}
                >
                    Чернетку буде видалено назавжди. Задачі лишаться у вашому банку.
                </ConfirmDialog>
            )}
        </form>
    );
}
