import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import { useToast } from '@/components/Toast/toastContext';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';

// Флеш живе одну відповідь, але макет монтується заново на кожній сторінці
// (і двічі в StrictMode). Показаний обʼєкт запамʼятовуємо, щоб не дублювати.
const shown = new WeakSet();

/**
 * Флеш `toast` (уже українською) і `error` (англійською з сервера — перекладаємо)
 * → повідомлення внизу екрана. Гостьові сторінки показують `error` у формі
 * (`Alert` на екрані входу), тож `GuestLayout` вимикає його тут: `{ errors: false }`.
 */
export function useFlashToasts({ errors = true } = {}) {
    const { flash } = usePage();
    const toast = useToast();

    useEffect(() => {
        if (!flash || shown.has(flash)) {
            return;
        }

        shown.add(flash);

        if (flash.toast) {
            toast.success(flash.toast);
        }

        if (errors && flash.error) {
            // Англійський текст на екрані — помилка, тож без перекладу — загальний текст.
            toast.error(translateMessage(flash.error) ?? FALLBACK_MESSAGE);
        }
    }, [errors, flash, toast]);
}
