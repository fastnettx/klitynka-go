import { useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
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
import { plural } from '@/utils/plural';
import { parseScore } from '@/utils/competitiveScore';
import './Nmt.css';

const number = (value) => String(value).replace('.', ',');

/** Спеціальності → текст, який приймає форма: порядок стовпців — як у додатку. Розділяє
    табуляція: крапка з комою може бути в самій назві. */
export function specialtiesToText(specialties) {
    return specialties
        .map(({ code, creative, electives: k4, history, math, name, supported, ukrainian }) =>
            [
                code,
                name,
                ...[
                    ukrainian,
                    math,
                    history,
                    k4.foreign,
                    k4.biology,
                    k4.physics,
                    k4.chemistry,
                    k4.literature,
                    k4.geography,
                ].map(number),
                creative > 0 ? number(creative) : '-',
                ...(supported ? ['+'] : []),
            ].join('\t'),
        )
        .join('\n');
}

/** Коефіцієнти НМТ (`/admin/nmt/coefficients`): дані калькулятора, один набір на рік. */
export default function Coefficients({ sets = [] }) {
    const form = useForm({ year: '', source: '', support_factor: '', rows: '' });
    const errors = translateFormErrors(form.errors);
    const [removing, setRemoving] = useState(null);
    const formRef = useRef(null);
    const replaces = sets.some((set) => String(set.year) === form.data.year);

    const submit = (event) => {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            year: data.year === '' ? null : Number(data.year),
            support_factor: parseScore(data.support_factor),
        }));
        form.post('/admin/nmt/coefficients', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    const edit = (set) => {
        form.clearErrors();
        form.setData({
            year: String(set.year),
            source: set.source,
            support_factor: number(set.data.support_factor),
            rows: specialtiesToText(set.data.specialties),
        });
        formRef.current?.scrollIntoView({ block: 'start' });
    };

    return (
        <AdminLayout title="Коефіцієнти НМТ">
            <PageHeader
                back={{ label: 'Підготовка до НМТ', to: '/admin/nmt' }}
                description="Дані калькулятора конкурсного бала. Калькулятор бере найновіший рік. Вносьте лише з офіційного Порядку прийому."
                eyebrow="Підготовка до НМТ"
                title="Коефіцієнти предметів"
            />

            <Card as="section" aria-labelledby="nmt-coefficients-form">
                <h2 id="nmt-coefficients-form" ref={formRef}>
                    {replaces ? `Замінити коефіцієнти ${form.data.year} року` : 'Додати коефіцієнти'}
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
                        hint="Назва документа. Її видно на сторінці калькулятора."
                        label="Джерело"
                        maxLength={255}
                        onChange={(event) => form.setData('source', event.target.value)}
                        value={form.data.source}
                    />
                    <Input
                        error={errors.support_factor}
                        hint="Множник для заяв із пріоритетом 1–2 на спеціальності з особливою підтримкою. У 2026 році — 1,02."
                        inputMode="decimal"
                        label="Галузевий коефіцієнт"
                        onChange={(event) => form.setData('support_factor', event.target.value)}
                        value={form.data.support_factor}
                    />
                    <Textarea
                        error={errors.rows}
                        hint="Рядок — спеціальність, клітинки через крапку з комою або табуляцію: код; назва; українська; математика; історія; іноземна; біологія; фізика; хімія; українська література; географія; творчий конкурс або «-». Плюс у кінці — особлива підтримка."
                        label="Таблиця"
                        onChange={(event) => form.setData('rows', event.target.value)}
                        rows={10}
                        value={form.data.rows}
                    />
                    <div>
                        <Button loading={form.processing} type="submit" variant="primary">
                            Зберегти коефіцієнти
                        </Button>
                    </div>
                </form>
            </Card>

            {sets.map((set) => (
                <Card as="section" aria-label={`Коефіцієнти ${set.year} року`} key={set.id}>
                    <div className="nmt-scale-header">
                        <h2>{set.year} рік</h2>
                        <span className="nmt-topic-actions">
                            <Button icon="pencil" onClick={() => edit(set)} size="sm">
                                Змінити
                            </Button>
                            <Button icon="trash" onClick={() => setRemoving(set)} size="sm" variant="ghost">
                                Видалити
                            </Button>
                        </span>
                    </div>
                    <p className="field-hint">Джерело: {set.source}</p>
                    <p className="field-hint">
                        {plural(set.data.specialties.length, 'спеціальність', 'спеціальності', 'спеціальностей')},
                        галузевий коефіцієнт {number(set.data.support_factor)}
                    </p>
                </Card>
            ))}

            {removing && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setRemoving(null)}
                    onConfirm={async () => {
                        await visit('delete', `/admin/nmt/coefficients/${removing.id}`);
                        setRemoving(null);
                    }}
                    title={`Видалити коефіцієнти ${removing.year} року?`}
                    tone="danger"
                >
                    Калькулятор перейде на попередній рік, а якщо його немає — зникне із сайту.
                </ConfirmDialog>
            )}
        </AdminLayout>
    );
}
