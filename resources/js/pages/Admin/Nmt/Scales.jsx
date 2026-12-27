import { useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Textarea } from '@/components/Textarea/Textarea';
import { NMT_LIMITS } from '@/constants/nmt';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';
import { visit } from '@/utils/inertiaVisit';
import './Nmt.css';

const toText = (points) => points.map(({ result, score }) => `${score} ${result}`).join('\n');

/** Шкали НМТ (`/admin/nmt/scales`): тестовий бал → бал 100–200, одна на рік. */
export default function Scales({ scales = [] }) {
    const form = useForm({ year: '', source: '', points: '' });
    const errors = translateFormErrors(form.errors);
    const [removing, setRemoving] = useState(null);
    const formRef = useRef(null);
    const replaces = scales.some((scale) => String(scale.year) === form.data.year);

    const submit = (event) => {
        event.preventDefault();
        form.transform((data) => ({ ...data, year: data.year === '' ? null : Number(data.year) }));
        form.post('/admin/nmt/scales', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    const edit = (scale) => {
        form.clearErrors();
        form.setData({
            year: String(scale.year),
            // Навчальну шкалу замінюють офіційною: джерело людина вкаже сама.
            source: scale.is_demo ? '' : (scale.source ?? ''),
            points: toText(scale.points),
        });
        formRef.current?.scrollIntoView({ block: 'start' });
    };

    return (
        <AdminLayout title="Шкала балів НМТ">
            <PageHeader
                back={{ label: 'Підготовка до НМТ', to: '/admin/nmt' }}
                description="Таблиця переведення тестового бала в бал 100–200. Беріть її лише з офіційного документа й указуйте джерело."
                eyebrow="Підготовка до НМТ"
                title="Шкала балів"
            />

            <Card as="section" aria-labelledby="nmt-scale-form">
                <h2 id="nmt-scale-form" ref={formRef}>
                    {replaces ? `Замінити шкалу ${form.data.year} року` : 'Додати шкалу'}
                </h2>
                <form className="nmt-scale-form" noValidate onSubmit={submit}>
                    <Input
                        error={errors.year}
                        label="Рік"
                        max={NMT_LIMITS.maxYear}
                        min={NMT_LIMITS.minYear}
                        onChange={(event) => form.setData('year', event.target.value)}
                        type="number"
                        value={form.data.year}
                    />
                    <Input
                        error={errors.source}
                        hint="Назва документа або посилання."
                        label="Джерело"
                        maxLength={255}
                        onChange={(event) => form.setData('source', event.target.value)}
                        value={form.data.source}
                    />
                    <Textarea
                        error={errors.points}
                        hint="Кожен рядок — тестовий бал і бал 100–200 через пробіл, табуляцію чи тире. Можна вставити два стовпці з таблиці. Балів, яких не досить, щоб скласти тест, не пишіть."
                        label="Таблиця"
                        onChange={(event) => form.setData('points', event.target.value)}
                        rows={10}
                        value={form.data.points}
                    />
                    <div>
                        <Button loading={form.processing} type="submit" variant="primary">
                            Зберегти шкалу
                        </Button>
                    </div>
                </form>
            </Card>

            {scales.map((scale) => (
                <Card as="section" aria-label={`Шкала ${scale.year} року`} key={scale.id}>
                    <div className="nmt-scale-header">
                        <h2>
                            {scale.year} рік {scale.is_demo && <Badge tone="warning">Навчальна, не офіційна</Badge>}
                        </h2>
                        <span className="nmt-topic-actions">
                            <Button icon="pencil" onClick={() => edit(scale)} size="sm">
                                Змінити
                            </Button>
                            <Button icon="trash" onClick={() => setRemoving(scale)} size="sm" variant="ghost">
                                Видалити
                            </Button>
                        </span>
                    </div>
                    {scale.source && <p className="field-hint">Джерело: {scale.source}</p>}
                    <ul className="nmt-scale-points">
                        {scale.points.map(({ result, score }) => (
                            <li key={score}>
                                {score} → <strong>{result}</strong>
                            </li>
                        ))}
                    </ul>
                </Card>
            ))}

            {removing && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setRemoving(null)}
                    onConfirm={async () => {
                        await visit('delete', `/admin/nmt/scales/${removing.id}`);
                        setRemoving(null);
                    }}
                    title={`Видалити шкалу ${removing.year} року?`}
                    tone="danger"
                >
                    Без шкали повні тести цього року не можна опублікувати.
                </ConfirmDialog>
            )}
        </AdminLayout>
    );
}
