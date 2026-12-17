import { Link, useForm } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Input } from '@/components/Input/Input';
import { AuthCard } from '@/layouts/AuthCard';

export default function Register() {
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });

    function submit(event) {
        event.preventDefault();
        form.post('/register', { onFinish: () => form.reset('password', 'password_confirmation') });
    }

    function field(name) {
        return {
            error: form.errors[name],
            onChange: (event) => form.setData(name, event.target.value),
            value: form.data[name],
        };
    }

    return (
        <AuthCard title="Реєстрація">
            <form className="prototype__form" noValidate onSubmit={submit}>
                <Input autoComplete="name" label="Імʼя" {...field('name')} />
                <Input autoComplete="email" label="Пошта" type="email" {...field('email')} />
                <Input
                    autoComplete="new-password"
                    hint="Щонайменше 8 символів"
                    label="Пароль"
                    type="password"
                    {...field('password')}
                />
                <Input
                    autoComplete="new-password"
                    label="Пароль ще раз"
                    type="password"
                    {...field('password_confirmation')}
                />
                <Button block loading={form.processing} loadingText="Створюємо…" type="submit" variant="primary">
                    Зареєструватися
                </Button>
            </form>
            <p className="prototype__muted">
                Уже є акаунт? <Link href="/login">Увійти</Link>
            </p>
        </AuthCard>
    );
}
