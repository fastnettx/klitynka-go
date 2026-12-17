import { usePage } from '@inertiajs/react';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';

export default function Dashboard() {
    const { auth } = usePage().props;

    return (
        <AppLayout title="Мій кабінет">
            <PageHeader description={`Ви увійшли як ${auth.user.email}.`} title={`Вітаємо, ${auth.user.name}`} />
        </AppLayout>
    );
}
