import { usePage } from '@inertiajs/react';
import { AppShell } from './AppShell';
import { adminNavItemsFor } from './navItems';

/** Адмінка: той самий каркас, що й кабінет, але меню — розділи адміністратора за правами. */
export function AdminLayout({ children, title }) {
    const { auth } = usePage().props;

    return (
        <AppShell items={adminNavItemsFor(auth)} title={title}>
            {children}
        </AppShell>
    );
}
