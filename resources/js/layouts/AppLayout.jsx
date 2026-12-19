import { usePage } from '@inertiajs/react';
import { AppShell } from './AppShell';
import { navItemsFor } from './navItems';

/** Кабінет: меню за ролями користувача, лічильник непрочитаних сповіщень, «Адмінка» за `admin_access`. */
export function AppLayout({ children, title }) {
    const { admin_access: adminAccess, auth, notifications_unread: unread } = usePage().props;

    return (
        <AppShell items={navItemsFor(auth, unread ?? 0, Boolean(adminAccess))} title={title}>
            {children}
        </AppShell>
    );
}
