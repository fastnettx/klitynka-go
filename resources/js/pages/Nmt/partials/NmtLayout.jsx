import { usePage } from '@inertiajs/react';
import { AppLayout } from '@/layouts/AppLayout';
import { GuestLayout } from '@/layouts/GuestLayout';
import '../Nmt.css';

/** Розділ відкритий: хто увійшов, бачить його в кабінеті, гість — у каркасі лендінгу. */
export function NmtLayout({ children, title }) {
    const { auth } = usePage().props;

    if (auth?.user) {
        return <AppLayout title={title}>{children}</AppLayout>;
    }

    return (
        <GuestLayout title={title}>
            <main className="nmt-public">{children}</main>
        </GuestLayout>
    );
}
