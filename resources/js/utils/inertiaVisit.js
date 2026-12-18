import { router } from '@inertiajs/react';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';

/** Перша помилка з `errors` Inertia — українською. */
export function firstError(errors) {
    const message = Object.values(errors ?? {}).find((value) => typeof value === 'string' && value !== '');

    return message ? (translateMessage(message) ?? FALLBACK_MESSAGE) : '';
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
