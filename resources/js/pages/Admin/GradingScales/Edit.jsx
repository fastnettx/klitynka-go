import { useForm } from '@inertiajs/react';
import { AdminForm, AdminFormSection } from '@/components/AdminForm/AdminForm';
import { Field } from '@/components/Field/Field';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';

/** Оцінки, поріг яких задає адмін: 12…2. Оцінка 1 завжди від 0%. */
const EDITABLE_GRADES = Array.from({ length: 11 }, (_, index) => 12 - index);
const FIELDS = EDITABLE_GRADES.map((grade) => `min_${grade}`);

function ThresholdInput({ disabled = false, error, grade, hint, onChange, value }) {
    return (
        <Field error={error} hint={hint} label={`Оцінка ${grade}`}>
            {(controlProps) => (
                <div className="admin-suffix-input">
                    <input
                        className="control"
                        disabled={disabled}
                        inputMode="numeric"
                        max={100}
                        min={disabled ? 0 : 1}
                        onChange={onChange}
                        required={!disabled}
                        step={1}
                        type="number"
                        value={value}
                        {...controlProps}
                    />
                    <span aria-hidden="true" className="admin-suffix">
                        % і більше
                    </span>
                </div>
            )}
        </Field>
    );
}

/**
 * Пороги системної шкали (`/admin/grading-scales/{id}/edit`). Правила ті самі, що й
 * для шкали курсу (перевіряє сервер): вища оцінка — вищий поріг. Помилка стоїть біля
 * першої оцінки, поріг якої не вищий за попередній. Наявні курси зберігають свої оцінки.
 */
export default function Edit({ scale }) {
    const minByGrade = Object.fromEntries((scale?.thresholds ?? []).map((row) => [row.grade, row.min]));

    const form = useForm(
        Object.fromEntries(FIELDS.map((field, index) => [field, String(minByGrade[EDITABLE_GRADES[index]] ?? '')])),
    );
    const errors = translateFormErrors(form.errors);
    const otherError = Object.entries(errors).find(([field]) => !FIELDS.includes(field))?.[1];

    const submit = () => {
        form.transform((data) =>
            Object.fromEntries(
                Object.entries(data).map(([field, value]) => [field, value === '' ? null : Number(value)]),
            ),
        );
        form.put(`/admin/grading-scales/${scale.id}`, { preserveScroll: true });
    };

    return (
        <AdminLayout title="Пороги системної шкали">
            <PageHeader
                back={{ label: 'Шкали оцінок', to: '/admin/grading-scales' }}
                eyebrow="Шкали оцінок"
                title="Пороги системної шкали"
            />

            <AdminForm
                cancelHref="/admin/grading-scales"
                columns={1}
                error={otherError}
                onSubmit={submit}
                processing={form.processing}
            >
                <AdminFormSection
                    description="Найменший відсоток для кожної оцінки. Вища оцінка — вищий поріг. Нові пороги діють для курсів, створених після збереження; наявні курси зберігають свої оцінки."
                    title="Пороги"
                >
                    {EDITABLE_GRADES.map((grade) => (
                        <ThresholdInput
                            error={errors[`min_${grade}`]}
                            grade={grade}
                            key={grade}
                            onChange={(event) => form.setData(`min_${grade}`, event.target.value)}
                            value={form.data[`min_${grade}`]}
                        />
                    ))}
                    <ThresholdInput
                        disabled
                        grade={1}
                        hint="Оцінка 1 завжди від 0%: кожен відсоток має мати оцінку."
                        value="0"
                    />
                </AdminFormSection>
            </AdminForm>
        </AdminLayout>
    );
}
