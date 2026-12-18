import { usePage } from '@inertiajs/react';
import { AppShell } from './AppShell';
import { navItemsFor } from './navItems';

/** Кабінет: меню за ролями користувача, лічильник непрочитаних сповіщень. */
export function AppLayout({ children, title }) {
    const { auth, notifications_unread: unread } = usePage().props;

    return (
        <AppShell items={navItemsFor(auth, unread ?? 0)} title={title}>
            {children}
        </AppShell>
    );
}
