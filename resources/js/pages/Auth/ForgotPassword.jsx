import { Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Input } from '@/components/Input/Input';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AuthCard } from '@/layouts/AuthCard';

/** «Забули пароль?». Сервер відповідає однаково для будь-якої адреси й кладе її у флеш `sent`. */
export default function ForgotPassword() {
    const { flash } = usePage();
    const form = useForm({ email: '' });
    const [sentTo, setSentTo] = useState(flash?.sent ?? '');
    const errors = translateFormErrors(form.errors);

    if (flash?.sent && flash.sent !== sentTo) {
        setSentTo(flash.sent);
    }

    function submit(event) {
        event.preventDefault();
        form.post('/forgot-password');
    }

    return (
        <AuthCard
            description="Надішлемо на пошту посилання, за яким можна задати новий пароль."
            title="Відновлення пароля"
        >
            {sentTo ? (
                <Alert tone="success">
                    Якщо <strong>{sentTo}</strong> зареєстрована, лист уже в дорозі. Посилання дійсне 60 хвилин. Не
                    бачите листа — перевірте «Спам».
                </Alert>
            ) : (
                <form className="form-stack" noValidate onSubmit={submit}>
                    <Input
                        autoComplete="email"
                        error={errors.email}
                        label="Пошта"
                        name="email"
                        onChange={(event) => {
                            form.setData('email', event.target.value);
                            form.clearErrors('email');
                        }}
                        type="email"
                        value={form.data.email}
                    />
                    <Button block loading={form.processing} loadingText="Надсилаємо…" type="submit" variant="primary">
                        Надіслати посилання
                    </Button>
                </form>
            )}

            <p className="auth-card-switch">
                Згадали пароль? <Link href="/login">Увійдіть</Link>
            </p>
        </AuthCard>
    );
}
