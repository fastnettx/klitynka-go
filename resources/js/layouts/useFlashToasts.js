import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import { useToast } from '@/components/Toast/toastContext';

// Флеш живе одну відповідь, але макет монтується заново на кожній сторінці
// (і двічі в StrictMode). Показаний обʼєкт запамʼятовуємо, щоб не дублювати.
const shown = new WeakSet();

/** Флеш `toast` і `error` з `inertia.Flash` → повідомлення внизу екрана. */
export function useFlashToasts() {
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

        if (flash.error) {
            toast.error(flash.error);
        }
    }, [flash, toast]);
}
