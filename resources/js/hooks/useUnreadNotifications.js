import { router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';

export const POLL_INTERVAL_MS = 60_000;

// Повернення у вкладку дає і `focus`, і `visibilitychange` майже разом —
// другий запит у межах цього часу зайвий.
const MIN_GAP_MS = 2_000;

/**
 * Скільки непрочитаних сповіщень (shared prop `notifications_unread`). Число
 * приходить із кожною сторінкою; поки людина сидить на одній, перепитуємо
 * сервер раз на хвилину (лише видима вкладка) і одразу, коли вона повертається
 * у вкладку. Частковий `reload` бере тільки лічильник — форми й решта props
 * сторінки не чіпаються.
 */
export function useUnreadNotifications() {
    const count = usePage().props.notifications_unread ?? 0;

    useEffect(() => {
        let lastAt = Date.now();

        const refresh = () => {
            if (document.visibilityState === 'hidden' || Date.now() - lastAt < MIN_GAP_MS) {
                return;
            }

            lastAt = Date.now();
            router.reload({ only: ['notifications_unread', 'messages_unread'] });
        };

        const timerId = window.setInterval(refresh, POLL_INTERVAL_MS);

        window.addEventListener('focus', refresh);
        document.addEventListener('visibilitychange', refresh);

        return () => {
            window.clearInterval(timerId);
            window.removeEventListener('focus', refresh);
            document.removeEventListener('visibilitychange', refresh);
        };
    }, []);

    return count;
}
