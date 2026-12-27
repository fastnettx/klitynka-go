import { usePage } from '@inertiajs/react';
import { AppShell } from './AppShell';
import { navItemsFor } from './navItems';

/** Кабінет: меню за ролями користувача, лічильник непрочитаних сповіщень, «Адмінка» за `admin_access`, «Цікаві задачі» за `puzzles_enabled`. */
export function AppLayout({ children, title }) {
    const {
        admin_access: adminAccess,
        auth,
        free_learning: freeLearning,
        messages_unread: messagesUnread,
        nmt_enabled: nmtEnabled,
        notifications_unread: unread,
        open_reviews: openReviews,
        puzzles_enabled: puzzlesEnabled,
    } = usePage().props;

    return (
        <AppShell
            items={navItemsFor(auth, unread ?? 0, Boolean(adminAccess), puzzlesEnabled !== false, messagesUnread ?? 0, {
                freeLearning: Boolean(freeLearning),
                nmtEnabled: Boolean(nmtEnabled),
                openReviews: Boolean(openReviews),
            })}
            title={title}
        >
            {children}
        </AppShell>
    );
}
