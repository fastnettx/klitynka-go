import { Link, useForm } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AuthCard } from '@/layouts/AuthCard';

/**
 * Новий пароль за посиланням з листа: `/reset-password/{token}?email=…`. Після
 * успіху сервер веде на вхід із флешем `status` — його показує екран входу.
 */
export default function ResetPassword({ email = '', token = '' }) {
    const form = useForm({ token, email, password: '', password_confirmation: '' });
    const errors = translateFormErrors(form.errors);
    // Протермінований токен сервер повертає помилкою поля email, якого тут немає, —
    // тому показуємо її загальним повідомленням із посиланням на новий лист.
    const linkError = errors.email ?? errors.token;
    const isLinkBroken = !token || !email;

    function field(name) {
        return {
            error: errors[name],
            name,
            onChange: (event) => {
                form.setData(name, event.target.value);
                form.clearErrors(name);
            },
            value: form.data[name],
        };
    }

    function submit(event) {
        event.preventDefault();
        form.post('/reset-password', { onFinish: () => form.reset('password', 'password_confirmation') });
    }

    return (
        <AuthCard
            description={
                email ? (
                    <>
                        Для <strong>{email}</strong>
                    </>
                ) : null
            }
            title="Зміна пароля"
        >
            {isLinkBroken ? (
                <Alert tone="error">
                    Посилання неповне. Відкрийте його з листа ще раз або{' '}
                    <Link href="/forgot-password">попросіть нове</Link>.
                </Alert>
            ) : (
                <form className="form-stack" noValidate onSubmit={submit}>
                    <PasswordInput
                        autoComplete="new-password"
                        hint="Щонайменше 8 символів."
                        label="Новий пароль"
                        {...field('password')}
                    />
                    <PasswordInput
                        autoComplete="new-password"
                        label="Повторіть пароль"
                        {...field('password_confirmation')}
                    />

                    {linkError && (
                        <Alert tone="error">
                            {linkError} <Link href="/forgot-password">Попросити нове посилання</Link>
                        </Alert>
                    )}

                    <Button block loading={form.processing} loadingText="Зберігаємо…" type="submit" variant="primary">
                        Зберегти пароль
                    </Button>
                </form>
            )}
        </AuthCard>
    );
}
