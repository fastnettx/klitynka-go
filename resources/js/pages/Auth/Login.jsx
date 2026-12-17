import { Link, useForm } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Input } from '@/components/Input/Input';
import { AuthCard } from '@/layouts/AuthCard';

export default function Login() {
    const form = useForm({ email: '', password: '' });

    function submit(event) {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }

    return (
        <AuthCard title="Вхід">
            <form className="prototype__form" noValidate onSubmit={submit}>
                <Input
                    autoComplete="email"
                    error={form.errors.email}
                    label="Пошта"
                    onChange={(event) => form.setData('email', event.target.value)}
                    type="email"
                    value={form.data.email}
                />
                <Input
                    autoComplete="current-password"
                    error={form.errors.password}
                    label="Пароль"
                    onChange={(event) => form.setData('password', event.target.value)}
                    type="password"
                    value={form.data.password}
                />
                <Button block loading={form.processing} loadingText="Входимо…" type="submit" variant="primary">
                    Увійти
                </Button>
            </form>
            <p className="prototype__muted">
                Ще немає акаунта? <Link href="/register">Зареєструватися</Link>
            </p>
        </AuthCard>
    );
}
