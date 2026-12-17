import { Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { GoogleButton } from '@/components/GoogleButton/GoogleButton';
import { Input } from '@/components/Input/Input';
import { PRIVACY_PATH, TERMS_PATH } from '@/components/LegalLinks/LegalLinks';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { ResendVerification } from '@/components/ResendVerification/ResendVerification';
import { googleAuthErrorMessage } from '@/constants/googleAuthErrors';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AuthCard } from '@/layouts/AuthCard';

/**
 * Реєстрація. Сервер після успіху повертає сюди ж із флешем `registered` (пошта),
 * і сторінка показує «Перевірте пошту». Флеш живе одну відповідь, а «Надіслати
 * лист ще раз» робить ще один візит — тож адресу запамʼятовуємо в стані.
 */
export default function Register() {
    const { flash } = usePage();
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });
    const [registeredEmail, setRegisteredEmail] = useState(flash?.registered ?? '');
    const errors = translateFormErrors(form.errors);

    // Новий флеш після відправки форми — стан, похідний від пропсів, оновлюємо під час рендера.
    if (flash?.registered && flash.registered !== registeredEmail) {
        setRegisteredEmail(flash.registered);
    }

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
        form.post('/register', {
            onSuccess: () => form.reset(),
            onFinish: () => form.reset('password', 'password_confirmation'),
        });
    }

    if (registeredEmail) {
        return (
            <AuthCard
                description={
                    <>
                        Ми надіслали лист на <strong>{registeredEmail}</strong>. Відкрийте посилання з нього, щоб
                        підтвердити адресу, і потім увійдіть.
                    </>
                }
                title="Перевірте пошту"
            >
                <Alert>Листа немає? Перевірте «Спам» або надішліть його ще раз.</Alert>
                <ResendVerification email={registeredEmail} />

                <p className="auth-card-switch">
                    Уже підтвердили? <Link href="/login">Увійдіть</Link>
                </p>
            </AuthCard>
        );
    }

    return (
        <AuthCard description="Створіть акаунт — це займе хвилину." title="Реєстрація">
            {flash?.google_error && <Alert tone="error">{googleAuthErrorMessage(flash.google_error)}</Alert>}

            <GoogleButton />

            <form className="form-stack" noValidate onSubmit={submit}>
                <Input autoComplete="name" label="Імʼя" {...field('name')} />
                <Input autoComplete="email" label="Пошта" type="email" {...field('email')} />
                <PasswordInput autoComplete="new-password" hint="Щонайменше 8 символів." {...field('password')} />
                <PasswordInput
                    autoComplete="new-password"
                    label="Повторіть пароль"
                    {...field('password_confirmation')}
                />

                <Button block loading={form.processing} loadingText="Створюємо…" type="submit" variant="primary">
                    Створити акаунт
                </Button>
            </form>

            <p className="auth-card-consent">
                Реєструючись поштою чи через Google, ви погоджуєтеся з{' '}
                <Link href={TERMS_PATH}>Умовами користування</Link> і{' '}
                <Link href={PRIVACY_PATH}>Політикою конфіденційності</Link>.
            </p>

            <p className="auth-card-switch">
                Уже маєте акаунт? <Link href="/login">Увійдіть</Link>
            </p>
        </AuthCard>
    );
}
