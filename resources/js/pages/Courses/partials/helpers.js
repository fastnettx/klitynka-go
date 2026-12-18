import { useCallback, useEffect, useRef } from 'react';
import { useToast } from '@/components/Toast/toastContext';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { copyText } from '@/utils/clipboard';

export { firstError, visit } from '@/utils/inertiaVisit';

/** Помилка під ключем, якого форма не показує (`group`, `member`, `status`…), — для загального `Alert`. */
export function hiddenError(errors, fields) {
    const entry = Object.entries(errors ?? {}).find(([field, message]) => !fields.includes(field) && message);

    return entry ? (translateMessage(entry[1]) ?? FALLBACK_MESSAGE) : '';
}

/** Посилання, за яким учень одразу потрапляє на екран вступу з уже введеним кодом. */
export function joinLink(code) {
    return `${window.location.origin}/join?code=${encodeURIComponent(code)}`;
}

/** Копіювання коду вступу чи посилання з ним — з тостом про результат. */
export function useCopy() {
    const toast = useToast();

    const copyCode = useCallback(
        async (code) => {
            if (await copyText(code)) {
                toast.success(`Код ${code} скопійовано`);
            } else {
                toast.error('Не вдалося скопіювати. Виділіть код і скопіюйте вручну.');
            }
        },
        [toast],
    );

    const copyLink = useCallback(
        async (code) => {
            if (await copyText(joinLink(code))) {
                toast.success('Посилання скопійовано');
            } else {
                toast.error('Не вдалося скопіювати. Виділіть код і скопіюйте вручну.');
            }
        },
        [toast],
    );

    return { copyCode, copyLink };
}

/**
 * Після закриття діалогу `Modal` повертає фокус на кнопку, що його відкрила.
 * Якщо тієї кнопки вже немає (групу видалили, тему прибрали), фокус ставимо
 * на `fallbackRef` — інакше він губиться на `<body>`.
 */
export function useFocusFallback(isOpen, fallbackRef) {
    const wasOpen = useRef(isOpen);

    useEffect(() => {
        const active = document.activeElement;

        if (wasOpen.current && !isOpen && (!active || active === document.body || !active.isConnected)) {
            fallbackRef.current?.focus();
        }

        wasOpen.current = isOpen;
    }, [isOpen, fallbackRef]);
}
