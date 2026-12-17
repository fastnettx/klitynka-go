import { router } from '@inertiajs/react';
import { useCallback, useEffect, useRef } from 'react';
import { useToast } from '@/components/Toast/toastContext';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { copyText } from '@/utils/clipboard';

/** Перша помилка з `errors` Inertia — українською. */
export function firstError(errors) {
    const message = Object.values(errors ?? {}).find((value) => typeof value === 'string' && value !== '');

    return message ? (translateMessage(message) ?? FALLBACK_MESSAGE) : '';
}

/** Помилка під ключем, якого форма не показує (`group`, `member`, `status`…), — для загального `Alert`. */
export function hiddenError(errors, fields) {
    const entry = Object.entries(errors ?? {}).find(([field, message]) => !fields.includes(field) && message);

    return entry ? (translateMessage(entry[1]) ?? FALLBACK_MESSAGE) : '';
}

/**
 * Візит Inertia як проміс для `ConfirmDialog`: успіх — resolve, помилка
 * (`errors` з будь-яким ключем) — reject з українським текстом, який діалог
 * покаже в себе. Сторінка лишається тією самою (стан і фокус не губляться).
 */
export function visit(method, url, data = {}) {
    return new Promise((resolve, reject) => {
        const options = {
            preserveScroll: true,
            onSuccess: () => resolve(),
            onError: (errors) => reject(new Error(firstError(errors) || FALLBACK_MESSAGE)),
            // Відповідь без успіху й без помилок (сторінка помилки, обрив) — діалог не має висіти.
            onFinish: () => resolve(),
        };

        if (method === 'delete') {
            router.delete(url, { ...options, data });
        } else {
            router[method](url, data, options);
        }
    });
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
