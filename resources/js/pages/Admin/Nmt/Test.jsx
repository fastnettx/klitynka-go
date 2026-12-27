import { useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { AdminForm } from '@/components/AdminForm/AdminForm';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { NMT_LIMITS, TEST_KINDS, toOptions } from '@/constants/nmt';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';
import { visit } from '@/utils/inertiaVisit';
import { Composer } from './partials/Composer';
import { isSame, toPayload } from './partials/composition';
import './Nmt.css';

const DEFAULT_DURATION = { full: '60', topic: '20' };

function Description({ onDirtyChange, readOnly, test, topics }) {
    const form = useForm({
        title: test?.title ?? '',
        year: String(test?.year ?? new Date().getFullYear()),
        kind: test?.kind ?? 'full',
        nmt_topic_id: test?.nmt_topic_id ? String(test.nmt_topic_id) : '',
        duration_minutes: String(test?.duration_minutes ?? DEFAULT_DURATION.full),
        is_official: test?.is_official ?? false,
        source: test?.source ?? '',
    });
    const { data, isDirty, setData } = form;
    const errors = translateFormErrors(form.errors);

    useEffect(() => onDirtyChange(isDirty), [isDirty, onDirtyChange]);

    const changeKind = (kind) =>
        setData((current) => ({
            ...current,
            kind,
            // Свій час не чіпаємо: міняємо лише типовий для попереднього виду.
            duration_minutes:
                current.duration_minutes === DEFAULT_DURATION[current.kind]
                    ? DEFAULT_DURATION[kind]
                    : current.duration_minutes,
        }));

    const submit = () => {
        form.transform((values) => ({
            ...values,
            year: values.year === '' ? null : Number(values.year),
            duration_minutes: values.duration_minutes === '' ? null : Number(values.duration_minutes),
            nmt_topic_id: values.kind === 'topic' && values.nmt_topic_id ? Number(values.nmt_topic_id) : null,
            source: values.source.trim() || null,
        }));

        if (test) {
            form.put(`/admin/nmt/tests/${test.id}`, { preserveScroll: true });
        } else {
            form.post('/admin/nmt/tests');
        }
    };

    return (
        <AdminForm
            canSubmit={!readOnly}
            columns={2}
            error={errors.test}
            onSubmit={submit}
            processing={form.processing}
            submitLabel={test ? 'Зберегти опис' : 'Створити тест'}
        >
            <Input
                disabled={readOnly}
                error={errors.title}
                label="Назва"
                maxLength={120}
                onChange={(event) => setData('title', event.target.value)}
                value={data.title}
            />
            <Input
                disabled={readOnly}
                error={errors.year}
                hint="За шкалою цього року рахується бал 100–200."
                label="Рік"
                max={NMT_LIMITS.maxYear}
                min={NMT_LIMITS.minYear}
                onChange={(event) => setData('year', event.target.value)}
                type="number"
                value={data.year}
            />
            <Select
                disabled={readOnly}
                error={errors.kind}
                label="Вид"
                onChange={(event) => changeKind(event.target.value)}
                options={toOptions(TEST_KINDS)}
                value={data.kind}
            />
            {data.kind === 'topic' && (
                <Select
                    disabled={readOnly}
                    error={errors.nmt_topic_id}
                    hint={topics.length === 0 ? 'Тем ще немає — додайте їх на сторінці «Теми».' : undefined}
                    label="Тема"
                    onChange={(event) => setData('nmt_topic_id', event.target.value)}
                    value={data.nmt_topic_id}
                >
                    <option value="">Оберіть тему</option>
                    {topics.map((topic) => (
                        <option key={topic.id} value={topic.id}>
                            {topic.name}
                        </option>
                    ))}
                </Select>
            )}
            <Input
                disabled={readOnly}
                error={errors.duration_minutes}
                label="Час, хвилин"
                max={NMT_LIMITS.duration}
                min={1}
                onChange={(event) => setData('duration_minutes', event.target.value)}
                type="number"
                value={data.duration_minutes}
            />
            <Input
                disabled={readOnly}
                error={errors.source}
                hint="Для офіційних завдань обовʼязково: документ або посилання."
                label="Джерело завдань"
                maxLength={255}
                onChange={(event) => setData('source', event.target.value)}
                value={data.source}
            />
            <Checkbox
                checked={data.is_official}
                disabled={readOnly}
                label="Офіційні завдання минулих років"
                onChange={(event) => setData('is_official', event.target.checked)}
            />
        </AdminForm>
    );
}

function Publication({ isDirty, test }) {
    const [isBusy, setIsBusy] = useState(false);
    const [error, setError] = useState('');
    // Відмова експорту приходить редіректом сюди: файл — звичайне посилання.
    const exportError = translateFormErrors(usePage().props.errors).export;
    const [isRemoving, setIsRemoving] = useState(false);

    const setPublished = () => {
        setIsBusy(true);
        setError('');
        visit('put', `/admin/nmt/tests/${test.id}/publication`, { published: !test.is_published })
            .catch((reason) => setError(reason.message))
            .finally(() => setIsBusy(false));
    };

    return (
        <Card as="section" aria-labelledby="nmt-publication">
            <h2 id="nmt-publication">
                Статус{' '}
                <Badge dot tone={test.is_published ? 'success' : 'neutral'}>
                    {test.is_published ? 'Опубліковано' : 'Приховано'}
                </Badge>
            </h2>
            <p className="field-hint">
                {test.is_published && 'Поки тест опубліковано, його опис і склад змінити не можна.'}
                {!test.is_published && isDirty && 'Спершу збережіть зміни в описі й складі тесту.'}
                {!test.is_published && !isDirty && 'Тест бачите лише ви.'}
                {test.has_attempts && ' Тест уже проходили, тож змінити або видалити його не можна.'}
            </p>
            {(error || exportError) && <Alert tone="error">{error || exportError}</Alert>}
            <div className="form-actions">
                <Button
                    disabled={isDirty}
                    loading={isBusy}
                    onClick={setPublished}
                    variant={test.is_published ? 'secondary' : 'primary'}
                >
                    {test.is_published ? 'Приховати' : 'Опублікувати'}
                </Button>
                {/* Звичайне посилання, а не візит Inertia: відповідь — файл. */}
                {test.problems.length > 0 && !isDirty && (
                    <a className="nmt-download" href={`/admin/nmt/tests/${test.id}/export`}>
                        Завантажити файлом
                    </a>
                )}
                {!test.is_published && !test.has_attempts && (
                    <Button icon="trash" onClick={() => setIsRemoving(true)} variant="danger">
                        Видалити тест
                    </Button>
                )}
            </div>

            {isRemoving && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setIsRemoving(false)}
                    onConfirm={() => visit('delete', `/admin/nmt/tests/${test.id}`)}
                    title={`Видалити тест «${test.title}»?`}
                    tone="danger"
                >
                    Задачі лишаться в банку.
                </ConfirmDialog>
            )}
        </Card>
    );
}

/** Опис, склад і публікація тесту НМТ (`/admin/nmt/tests/create`, `…/{id}/edit`). */
export default function Test({ bank = [], search = '', test, topics = [] }) {
    const [items, setItems] = useState(test?.problems ?? []);
    const [isSaving, setIsSaving] = useState(false);
    const [error, setError] = useState('');
    const [isDescriptionDirty, setIsDescriptionDirty] = useState(false);
    const title = test ? test.title : 'Новий тест';
    const readOnly = Boolean(test && (test.is_published || test.has_attempts));
    const isDirty = Boolean(test) && !isSame(items, test.problems);

    const save = () => {
        setIsSaving(true);
        setError('');
        visit('put', `/admin/nmt/tests/${test.id}/problems`, { problems: toPayload(items) })
            .catch((reason) => setError(reason.message))
            .finally(() => setIsSaving(false));
    };

    return (
        <AdminLayout title={title}>
            <PageHeader
                back={{ label: 'Підготовка до НМТ', to: '/admin/nmt' }}
                eyebrow="Підготовка до НМТ"
                title={title}
            />

            <Description onDirtyChange={setIsDescriptionDirty} readOnly={readOnly} test={test} topics={topics} />

            {test && (
                <>
                    <Composer
                        bank={bank}
                        error={error}
                        isDirty={isDirty}
                        isSaving={isSaving}
                        items={items}
                        onChange={setItems}
                        onSave={save}
                        readOnly={readOnly}
                        search={search}
                        test={test}
                        topics={topics}
                    />
                    <Publication isDirty={isDirty || isDescriptionDirty} test={test} />
                </>
            )}
        </AdminLayout>
    );
}
