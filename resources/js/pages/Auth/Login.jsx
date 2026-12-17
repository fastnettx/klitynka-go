import { Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { GoogleButton } from '@/components/GoogleButton/GoogleButton';
import { Input } from '@/components/Input/Input';
import { PRIVACY_PATH, TERMS_PATH } from '@/components/LegalLinks/LegalLinks';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { ResendVerification } from '@/components/ResendVerification/ResendVerification';
import { EMAIL_NOT_VERIFIED, RESEND_SENT_STATUS } from '@/constants/authMessages';
import { googleAuthErrorMessage } from '@/constants/googleAuthErrors';
import { FALLBACK_MESSAGE, translateFormErrors, translateMessage } from '@/i18n/errors.uk';
import { AuthCard } from '@/layouts/AuthCard';

/**
 * Вхід поштою або через Google. Флеш: `google_error` (код невдалого входу через
 * Google), `status` (після нового пароля), `error` (акаунт вимкнули під час сесії) —
 * усе англійською чи кодом, тож перекладаємо. Непідтверджена пошта → блок
 * «Надіслати лист ще раз».
 */
export default function Login() {
    const { flash } = usePage();
    // «Запамʼятати» завжди: у PHP-версії вхід жив, доки людина сама не вийде.
    const form = useForm({ email: '', password: '', remember: true });
    const [unverifiedEmail, setUnverifiedEmail] = useState('');
    const errors = translateFormErrors(form.errors);

    const statusText = flash?.status && flash.status !== RESEND_SENT_STATUS ? translateMessage(flash.status) : null;
    const flashError = flash?.error ? (translateMessage(flash.error) ?? FALLBACK_MESSAGE) : null;

    function change(field) {
        return (event) => {
            form.setData(field, event.target.value);
            form.clearErrors(field);
        };
    }

    function submit(event) {
        event.preventDefault();
        setUnverifiedEmail('');

        form.post('/login', {
            onError: (serverErrors) => {
                if (serverErrors.email === EMAIL_NOT_VERIFIED) {
                    setUnverifiedEmail(form.data.email.trim().toLowerCase());
                }
            },
            onFinish: () => form.reset('password'),
        });
    }

    return (
        <AuthCard description="З поверненням!" title="Вхід">
            {flash?.google_error && <Alert tone="error">{googleAuthErrorMessage(flash.google_error)}</Alert>}
            {flashError && <Alert tone="error">{flashError}</Alert>}
            {statusText && <Alert tone="success">{statusText}</Alert>}

            <GoogleButton>Увійти через Google</GoogleButton>

            <form className="form-stack" noValidate onSubmit={submit}>
                <Input
                    autoComplete="email"
                    error={errors.email}
                    label="Пошта"
                    name="email"
                    onChange={change('email')}
                    type="email"
                    value={form.data.email}
                />
                <PasswordInput
                    autoComplete="current-password"
                    error={errors.password}
                    name="password"
                    onChange={change('password')}
                    value={form.data.password}
                />

                {unverifiedEmail && <ResendVerification email={unverifiedEmail} />}

                <Button block loading={form.processing} loadingText="Входимо…" type="submit" variant="primary">
                    Увійти
                </Button>
            </form>

            <p className="auth-card-switch">
                <Link href="/forgot-password">Забули пароль?</Link>
            </p>
            <p className="auth-card-switch">
                Ще немає акаунта? <Link href="/register">Зареєструйтеся</Link>
            </p>
            {/* Google створює акаунт і звідси, тож згода — і на екрані входу. */}
            <p className="auth-card-consent">
                Входячи через Google уперше, ви погоджуєтеся з <Link href={TERMS_PATH}>Умовами користування</Link> і{' '}
                <Link href={PRIVACY_PATH}>Політикою конфіденційності</Link>.
            </p>
        </AuthCard>
    );
}
