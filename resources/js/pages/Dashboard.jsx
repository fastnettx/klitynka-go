import { router, usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { AuthCard } from '@/layouts/AuthCard';

export default function Dashboard() {
    const { auth } = usePage().props;

    return (
        <AuthCard title={`Вітаємо, ${auth.user.name}`}>
            <p className="prototype__muted">Ви увійшли як {auth.user.email}.</p>
            <Button onClick={() => router.post('/logout')}>Вийти</Button>
        </AuthCard>
    );
}
