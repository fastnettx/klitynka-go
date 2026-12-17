import { useForm } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Input } from '@/components/Input/Input';
import { Modal } from '@/components/Modal/Modal';
import { Select } from '@/components/Select/Select';
import { GROUP_COLORS } from '@/constants/groups';
import { translateFormErrors } from '@/i18n/errors.uk';
import { hiddenError } from './helpers';

export const GROUP_FIELDS = ['name', 'color'];

const INDIVIDUAL = '';

/** Назва й колір групи — для нової групи й для зміни наявної. `errors` — уже перекладені. */
export function GroupFields({ disabled, errors, form }) {
    const field = (name) => ({
        disabled,
        error: errors[name],
        name,
        onChange: (event) => {
            form.setData(name, event.target.value);
            form.clearErrors(name);
        },
        value: form.data[name],
    });

    return (
        <>
            <Input label="Назва групи" maxLength={60} placeholder="8-А" {...field('name')} />
            <Select label="Колір" options={GROUP_COLORS} {...field('color')} />
        </>
    );
}

export function EditGroupDialog({ group, onClose }) {
    const form = useForm({ name: group.name, color: group.color });
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, GROUP_FIELDS);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({ name: data.name.trim(), color: data.color }));
        form.put(`/groups/${group.id}`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal dismissible={!form.processing} onClose={onClose} title={`Група «${group.name}»`}>
            <form className="form-stack" noValidate onSubmit={submit}>
                <GroupFields disabled={form.processing} errors={errors} form={form} />

                {message && <Alert tone="error">{message}</Alert>}

                <div className="form-actions">
                    <Button disabled={form.processing} onClick={onClose}>
                        Скасувати
                    </Button>
                    <Button loading={form.processing} loadingText="Зберігаємо…" type="submit" variant="primary">
                        Зберегти
                    </Button>
                </div>
            </form>
        </Modal>
    );
}

/**
 * Архівування групи: учні або переходять в іншу активну групу, або стають
 * індивідуальними. Код архівної групи перестає працювати.
 */
export function ArchiveGroupDialog({ group, groups, onClose }) {
    const form = useForm({ move_to_group_id: INDIVIDUAL });
    const targets = groups.filter((item) => !item.is_archived && item.id !== group.id);
    const hasStudents = (group.students_count ?? 0) > 0;
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, hasStudents ? ['move_to_group_id'] : []);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({
            move_to_group_id: data.move_to_group_id === INDIVIDUAL ? null : Number(data.move_to_group_id),
        }));
        form.post(`/groups/${group.id}/archive`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal dismissible={!form.processing} onClose={onClose} size="sm" title={`Перенести «${group.name}» в архів?`}>
            <form className="form-stack" noValidate onSubmit={submit}>
                <p className="course-text">Код групи перестане працювати. Групу можна буде повернути з архіву.</p>

                {hasStudents && (
                    <Select
                        disabled={form.processing}
                        error={errors.move_to_group_id}
                        hint="Учні нікуди не зникнуть: їхні роботи й оцінки лишаються."
                        label="Куди перевести учнів"
                        name="move_to_group_id"
                        onChange={(event) => {
                            form.setData('move_to_group_id', event.target.value);
                            form.clearErrors();
                        }}
                        options={[
                            { value: INDIVIDUAL, label: 'Зробити індивідуальними' },
                            ...targets.map((item) => ({ value: String(item.id), label: `У групу «${item.name}»` })),
                        ]}
                        value={form.data.move_to_group_id}
                    />
                )}

                {message && <Alert tone="error">{message}</Alert>}

                <div className="form-actions">
                    <Button disabled={form.processing} onClick={onClose}>
                        Скасувати
                    </Button>
                    <Button loading={form.processing} loadingText="Переносимо…" type="submit" variant="primary">
                        Перенести в архів
                    </Button>
                </div>
            </form>
        </Modal>
    );
}
