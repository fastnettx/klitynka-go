import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import { AdminForm, AdminFormWide } from '@/components/AdminForm/AdminForm';
import { Button } from '@/components/Button/Button';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout, useAdminCan } from '@/layouts/AdminLayout';
import { fromDateTimeLocal, toDateTimeLocal } from '@/utils/formatDate';
import { visit } from '@/utils/inertiaVisit';
import { ActivationDialog } from './partials/ActivationDialog';

const FIELDS = ['name', 'email', 'email_verified_at', 'password', 'roles'];

/**
 * Створення й редагування користувача. Хто має лише право на ролі, бачить
 * профіль, але змінює тільки ролі; свої ролі змінити не можна. Новий акаунт
 * створює адміністратор, тож пошта вважається підтвердженою (поле вже має дату).
 * Видалення — з цієї сторінки, з підтвердженням: правила перевіряє сервер.
 */
export default function Form({ can: pageCan, roles = [], user = null }) {
    const can = useAdminCan(pageCan);
    const isEdit = Boolean(user);
    const canProfile = isEdit ? Boolean(can.profile) : true;
    const canRoles = Boolean(can.roles);
    const isSelf = Boolean(user?.is_self);
    const [dialog, setDialog] = useState(null);

    const form = useForm({
        name: user?.name ?? '',
        email: user?.email ?? '',
        email_verified_at: isEdit ? toDateTimeLocal(user.email_verified_at) : toDateTimeLocal(new Date().toISOString()),
        password: '',
        roles: user?.roles ?? [],
    });

    const errors = translateFormErrors(form.errors);
    const otherError = Object.entries(errors).find(([field]) => !FIELDS.includes(field))?.[1];

    const toggleRole = (role, checked) =>
        form.setData(
            'roles',
            checked ? [...form.data.roles, role] : form.data.roles.filter((current) => current !== role),
        );

    const submit = () => {
        form.transform((data) => ({
            ...data,
            email: data.email.trim(),
            email_verified_at: fromDateTimeLocal(data.email_verified_at),
        }));

        if (isEdit) {
            form.put(`/admin/users/${user.id}`, {
                preserveScroll: true,
                onSuccess: () => form.setData('password', ''),
            });
        } else {
            // Після створення сервер веде на сторінку редагування тієї самої форми — стан
            // форми лишається, тож пароль треба стерти, інакше «Зберегти» надішле його знову.
            form.post('/admin/users', {
                onSuccess: () => form.setData('password', ''),
            });
        }
    };

    const title = isEdit ? user.name : 'Створити користувача';

    return (
        <AdminLayout title={title}>
            <PageHeader
                actions={
                    isEdit &&
                    (can.activate || can.delete) && (
                        <>
                            {can.activate && (
                                <Button
                                    onClick={() => setDialog('activation')}
                                    variant={user.is_active ? 'danger' : 'secondary'}
                                >
                                    {user.is_active ? 'Вимкнути' : 'Увімкнути'}
                                </Button>
                            )}
                            {can.delete && (
                                <Button icon="trash" onClick={() => setDialog('delete')} variant="danger">
                                    Видалити
                                </Button>
                            )}
                        </>
                    )
                }
                back={{ label: 'Користувачі', to: '/admin/users' }}
                eyebrow="Користувачі"
                title={title}
            />

            <AdminForm
                canSubmit={canProfile || (canRoles && !isSelf)}
                cancelHref="/admin/users"
                error={otherError}
                onSubmit={submit}
                processing={form.processing}
                submitLabel={isEdit ? 'Зберегти' : 'Створити'}
            >
                <Input
                    autoComplete="off"
                    disabled={!canProfile}
                    error={errors.name}
                    label="Імʼя"
                    maxLength={255}
                    onChange={(event) => form.setData('name', event.target.value)}
                    required
                    value={form.data.name}
                />
                <Input
                    autoComplete="off"
                    disabled={!canProfile}
                    error={errors.email}
                    label="Пошта"
                    maxLength={255}
                    onChange={(event) => form.setData('email', event.target.value)}
                    required
                    type="email"
                    value={form.data.email}
                />
                <Input
                    disabled={!canProfile}
                    error={errors.email_verified_at}
                    label="Пошту підтверджено"
                    onChange={(event) => form.setData('email_verified_at', event.target.value)}
                    type="datetime-local"
                    value={form.data.email_verified_at}
                />
                <PasswordInput
                    autoComplete="new-password"
                    disabled={!canProfile}
                    error={errors.password}
                    hint={isEdit ? 'Залиште порожнім, щоб не змінювати.' : undefined}
                    label="Пароль"
                    maxLength={255}
                    minLength={8}
                    onChange={(event) => form.setData('password', event.target.value)}
                    required={!isEdit}
                    value={form.data.password}
                />

                {canRoles && (
                    <AdminFormWide>
                        <fieldset className="admin-checkbox-group" disabled={isSelf}>
                            <legend>Ролі</legend>
                            {roles.map((role) => (
                                <Checkbox
                                    checked={form.data.roles.includes(role.value)}
                                    key={role.value}
                                    label={role.label}
                                    onChange={(event) => toggleRole(role.value, event.target.checked)}
                                />
                            ))}
                            <p className="field-hint">
                                {isSelf
                                    ? 'Свої ролі змінити не можна: так легко втратити доступ до адмінки.'
                                    : 'Викладачем людину зазвичай робить підтверджена заявка.'}
                            </p>
                            {errors.roles && <p className="field-error">{errors.roles}</p>}
                        </fieldset>
                    </AdminFormWide>
                )}
            </AdminForm>

            {dialog === 'activation' && (
                <ActivationDialog
                    onClose={() => setDialog(null)}
                    onConfirm={() =>
                        visit('post', `/admin/users/${user.id}/activation`, { is_active: !user.is_active })
                    }
                    user={user}
                />
            )}

            {dialog === 'delete' && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setDialog(null)}
                    onConfirm={async () => {
                        await visit('delete', `/admin/users/${user.id}`);
                        setDialog(null);
                    }}
                    title="Видалити користувача?"
                >
                    Акаунт і дані людини буде видалено назавжди. Якщо потрібно лише закрити вхід — вимкніть акаунт.
                </ConfirmDialog>
            )}
        </AdminLayout>
    );
}
