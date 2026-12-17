import { Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Input } from '@/components/Input/Input';
import { RESEND_SENT_MESSAGE } from '@/constants/authMessages';
import { translateFormErrors, translateMessage } from '@/i18n/errors.uk';
import { AuthCard } from '@/layouts/AuthCard';

const TEXTS = {
    verified: { title: 'Пошту підтверджено', text: 'Дякуємо! Тепер можна увійти й почати.' },
    already: { title: 'Пошта вже підтверджена', text: 'Цим посиланням уже користувалися. Просто увійдіть.' },
    invalid: {
        title: 'Посилання не спрацювало',
        text: 'Воно застаріло (діє 60 хвилин) або вже недійсне. Надішлемо нове — вкажіть пошту.',
    },
};

/** Сюди сервер веде після переходу за посиланням із листа: `status` — verified, already чи invalid. */
export default function Verified({ status }) {
    const { auth } = usePage().props;
    const key = Object.hasOwn(TEXTS, status ?? '') ? status : 'invalid';
    const { title, text } = TEXTS[key];

    return (
        <AuthCard description={text} title={title}>
            {key === 'invalid' ? (
                <ResendForm />
            ) : (
                <Button block to={auth?.user ? '/' : '/login'} variant="primary">
                    {auth?.user ? 'Продовжити' : 'Увійти'}
                </Button>
            )}
        </AuthCard>
    );
}

function ResendForm() {
    const { flash } = usePage();
    const form = useForm({ email: '' });
    const [isSent, setIsSent] = useState(false);
    const errors = translateFormErrors(form.errors);
    const sentText = flash?.status ? (translateMessage(flash.status) ?? RESEND_SENT_MESSAGE) : RESEND_SENT_MESSAGE;

    function submit(event) {
        event.preventDefault();
        setIsSent(false);
        form.post('/email/verification-notification', { onSuccess: () => setIsSent(true) });
    }

    return (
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
            {isSent && <Alert tone="success">{sentText}</Alert>}
            <Button block loading={form.processing} loadingText="Надсилаємо…" type="submit" variant="primary">
                Надіслати новий лист
            </Button>
            <p className="auth-card-switch">
                <Link href="/login">До входу</Link>
            </p>
        </form>
    );
}
