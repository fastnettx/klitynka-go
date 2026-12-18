import { translateError, translateMessage } from '@/i18n/errors.uk';

/**
 * Запити робочого місця учня, які не міняють сторінку: автозбереження
 * відповіді й фото розвʼязку. Це JSON-ендпоїнти (не візити Inertia) — інакше
 * кожне натискання клавіші перечитувало б props і збивало набране.
 *
 * Помилка — `Error` з українським `message`, `errors` (поле → [текст]) і `status`.
 */

/** Laravel кладе CSRF-токен у куку `XSRF-TOKEN`; сервер чекає його в заголовку. */
function xsrfToken() {
    const cookie = document.cookie.split('; ').find((item) => item.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

async function failure(response) {
    const payload = await response.json().catch(() => ({}));
    const errors = Object.fromEntries(
        Object.entries(payload?.errors ?? {}).map(([field, messages]) => [
            field,
            (Array.isArray(messages) ? messages : [messages]).map((message) => translateError(message, 422)),
        ]),
    );
    const first = Object.values(errors)[0]?.[0];
    const error = new Error(first ?? translateError(payload?.message, response.status));

    error.errors = errors;
    error.status = response.status;

    return error;
}

async function request(url, { body, keepalive = false, method }) {
    const isForm = body instanceof FormData;
    const headers = { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' };
    const token = xsrfToken();

    if (token) {
        headers['X-XSRF-TOKEN'] = token;
    }

    if (body !== undefined && !isForm) {
        headers['Content-Type'] = 'application/json';
    }

    let response;

    try {
        response = await fetch(url, {
            method,
            body: body === undefined || isForm ? body : JSON.stringify(body),
            credentials: 'same-origin',
            headers,
            keepalive,
        });
    } catch {
        throw new Error(translateMessage('Failed to fetch'));
    }

    if (!response.ok) {
        throw await failure(response);
    }

    return response.status === 204 ? null : response.json().catch(() => null);
}

/**
 * Чернетка відповіді. `keepalive` — коли вкладку закривають: браузер
 * дошле запит, навіть якщо сторінки вже немає.
 */
export function saveAnswer(submissionId, problemId, value, { keepalive = false } = {}) {
    return request(`/submissions/${submissionId}/answers/${problemId}`, {
        method: 'PUT',
        body: { value },
        keepalive,
    });
}

export function uploadAnswerPhoto(submissionId, problemId, file) {
    const body = new FormData();

    body.append('file', file);

    return request(`/submissions/${submissionId}/answers/${problemId}/photos`, { method: 'POST', body });
}

export function deleteAnswerPhoto(submissionId, problemId, photoId) {
    return request(`/submissions/${submissionId}/answers/${problemId}/photos/${photoId}`, { method: 'DELETE' });
}
