import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { AdminForm, AdminFormSection, AdminFormWide } from '@/components/AdminForm/AdminForm';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { FALLBACK_MESSAGE, translateFormErrors, translateMessage } from '@/i18n/errors.uk';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { AnswerSpecFields } from '@/pages/Problems/partials/AnswerSpecFields';
import { FiguresField } from '@/pages/Problems/partials/FiguresField';
import '@/pages/Problems/ProblemEditor.css';
import { formToPayload, problemToForm } from '@/pages/Problems/partials/problemPayload';
import { firstError, visit } from '@/utils/inertiaVisit';

const ANSWER_TYPES = [
    { value: 'number', label: 'Число' },
    { value: 'expression', label: 'Вираз' },
    { value: 'choice', label: 'Один варіант' },
    { value: 'multi_choice', label: 'Кілька варіантів' },
];

const DIFFICULTIES = [
    { value: '1', label: '★ — легка, 1 зірка' },
    { value: '2', label: '★★ — середня, 2 зірки' },
    { value: '3', label: '★★★ — складна, 3 зірки' },
];

const STATUS_TONES = { draft: 'neutral', published: 'success', archived: 'warning' };
const FIELDS = ['title', 'statement', 'hint', 'solution', 'answer_type', 'difficulty'];

/** Форма головоломки: поля банку задач (тип і правильна відповідь) плюс підказка. */
function initialForm(puzzle) {
    const base = problemToForm({
        title: puzzle?.title ?? '',
        subject: 'math',
        statement: puzzle?.statement ?? '',
        solution: puzzle?.solution ?? '',
        answer_type: puzzle?.answer_type ?? 'number',
        answer_spec: puzzle?.answer_spec ?? {},
        difficulty: puzzle?.difficulty ?? 1,
    });

    return { ...base, hint: puzzle?.hint ?? '' };
}

function toPayload(data) {
    const { answer_spec: answerSpec, answer_type: answerType, solution, statement } = formToPayload(data);

    return {
        title: data.title.trim(),
        statement,
        hint: data.hint.trim() || null,
        solution,
        answer_type: answerType,
        answer_spec: answerSpec,
        difficulty: Number(data.difficulty),
    };
}

function uploadFigure(puzzleId, file) {
    return new Promise((resolve, reject) => {
        router.post(
            `/admin/puzzles/${puzzleId}/figures`,
            { file },
            {
                forceFormData: true,
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => resolve(),
                onError: (errors) =>
                    reject(new Error(translateMessage(errors.file) ?? (firstError(errors) || FALLBACK_MESSAGE))),
                onFinish: () => resolve(),
            },
        );
    });
}

function StatusPanel({ canDelete, puzzle }) {
    const [confirmDelete, setConfirmDelete] = useState(false);
    const setStatus = (status) =>
        router.put(`/admin/puzzles/${puzzle.id}/status`, { status }, { preserveScroll: true });

    return (
        <Card as="section" className="admin-form-card">
            <h2>
                Статус{' '}
                <Badge dot tone={STATUS_TONES[puzzle.status] ?? 'neutral'}>
                    {puzzle.status_label}
                </Badge>
            </h2>
            <p className="field-hint">
                {puzzle.status === 'draft' &&
                    'Чернетку бачите лише ви. Збережіть зміни й опублікуйте — тоді її побачать учні.'}
                {puzzle.status === 'published' &&
                    'Головоломку бачать усі учні. В архіві вона лишиться лише тим, хто вже розвʼязав.'}
                {puzzle.status === 'archived' &&
                    'Головоломку бачать лише ті, хто її розвʼязав. Зірки за неї лишаються.'}
            </p>
            <div className="form-actions">
                {puzzle.status !== 'published' && (
                    <Button icon="check" onClick={() => setStatus('published')} variant="primary">
                        {puzzle.status === 'draft' ? 'Опублікувати' : 'Повернути з архіву'}
                    </Button>
                )}
                {puzzle.status === 'published' && (
                    <Button icon="archive" onClick={() => setStatus('archived')}>
                        Сховати в архів
                    </Button>
                )}
                {canDelete && (
                    <Button icon="trash" onClick={() => setConfirmDelete(true)} variant="danger">
                        Видалити чернетку
                    </Button>
                )}
            </div>

            {confirmDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setConfirmDelete(false)}
                    onConfirm={() => {
                        setConfirmDelete(false);
                        visit('delete', `/admin/puzzles/${puzzle.id}`);
                    }}
                    title="Видалити чернетку?"
                    tone="danger"
                >
                    Головоломку «{puzzle.title}» буде видалено разом із малюнками. Повернути її не вийде.
                </ConfirmDialog>
            )}
        </Card>
    );
}

/**
 * Створення й редагування головоломки (`/admin/puzzles/create`, `…/{id}/edit`). Малюнки
 * й публікація — після першого збереження. Зміна відповіді опублікованої головоломки
 * не перераховує вже видані зірки.
 */
export default function Form({ can: pageCan, puzzle }) {
    const can = useAdminCan(pageCan);
    const form = useForm(initialForm(puzzle));
    const { data, setData } = form;
    const errors = translateFormErrors(form.errors);
    const otherError = Object.entries(errors).find(
        ([field]) => !FIELDS.includes(field) && !field.startsWith('answer_spec.'),
    )?.[1];
    const title = puzzle ? 'Головоломка' : 'Нова головоломка';

    const submit = () => {
        form.transform(toPayload);

        if (puzzle) {
            form.put(`/admin/puzzles/${puzzle.id}`, { preserveScroll: true });
        } else {
            form.post('/admin/puzzles');
        }
    };

    const options =
        data.answer_type === 'choice' || data.answer_type === 'multi_choice'
            ? data.answers[data.answer_type].options.filter((option) => option.trim() !== '')
            : [];

    return (
        <AdminLayout title={title}>
            <PageHeader back={{ label: 'Головоломки', to: '/admin/puzzles' }} eyebrow="Головоломки" title={title} />

            <AdminForm
                cancelHref="/admin/puzzles"
                columns={1}
                error={otherError}
                onSubmit={submit}
                processing={form.processing}
                submitLabel={puzzle ? 'Зберегти' : 'Створити чернетку'}
            >
                <AdminFormSection columns={2} title="Умова">
                    <Input
                        error={errors.title}
                        label="Назва"
                        maxLength={120}
                        onChange={(event) => setData('title', event.target.value)}
                        value={data.title}
                    />
                    <Select
                        error={errors.difficulty}
                        hint="Стільки зірок учень отримає за першу правильну відповідь."
                        label="Складність"
                        onChange={(event) => setData('difficulty', event.target.value)}
                        options={DIFFICULTIES}
                        value={String(data.difficulty)}
                    />
                    <AdminFormWide>
                        <Textarea
                            error={errors.statement}
                            hint="Формули — між знаками долара: $x^2 + 1$."
                            label="Умова"
                            onChange={(event) => setData('statement', event.target.value)}
                            rows={6}
                            value={data.statement}
                        />
                    </AdminFormWide>
                </AdminFormSection>

                <AdminFormSection
                    columns={1}
                    description="Перевіряє система, тож відповідь — число, вираз або варіанти."
                    title="Відповідь"
                >
                    <Select
                        error={errors.answer_type}
                        label="Тип відповіді"
                        onChange={(event) => setData('answer_type', event.target.value)}
                        options={ANSWER_TYPES}
                        value={data.answer_type}
                    />
                    <AnswerSpecFields
                        answer={data.answers[data.answer_type]}
                        errors={errors}
                        onChange={(answer) => setData('answers', { ...data.answers, [data.answer_type]: answer })}
                        type={data.answer_type}
                    />
                </AdminFormSection>

                <AdminFormSection columns={1} title="Допомога учневі">
                    <Textarea
                        error={errors.hint}
                        hint="Необовʼязково. Учень побачить після першої неправильної відповіді."
                        label="Підказка"
                        onChange={(event) => setData('hint', event.target.value)}
                        rows={2}
                        value={data.hint}
                    />
                    <Textarea
                        error={errors.solution}
                        hint="Необовʼязково. Учень побачить після правильної відповіді."
                        label="Розвʼязок"
                        onChange={(event) => setData('solution', event.target.value)}
                        rows={4}
                        value={data.solution}
                    />
                </AdminFormSection>

                <AdminFormSection columns={1} title="Як побачить учень">
                    <ProblemStatement figures={puzzle?.figures ?? []} statement={data.statement || 'Тут буде умова.'} />
                    {options.length > 0 && (
                        <ol className="field-hint">
                            {options.map((option, index) => (
                                <li key={index}>{option}</li>
                            ))}
                        </ol>
                    )}
                </AdminFormSection>
            </AdminForm>

            {puzzle ? (
                <>
                    <Card as="section" className="admin-form-card">
                        <h2>Малюнки</h2>
                        <FiguresField
                            figures={puzzle.figures ?? []}
                            onDelete={(figure) => visit('delete', `/admin/puzzles/${puzzle.id}/figures/${figure.id}`)}
                            onUpload={(file) => uploadFigure(puzzle.id, file)}
                            problemId={puzzle.id}
                        />
                    </Card>
                    <StatusPanel canDelete={Boolean(can.delete)} puzzle={puzzle} />
                </>
            ) : (
                <p className="field-hint">Малюнки й публікація — після збереження чернетки.</p>
            )}
        </AdminLayout>
    );
}
