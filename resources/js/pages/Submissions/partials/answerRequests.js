import { jsonRequest as request } from '@/utils/jsonRequest';

/**
 * Запити робочого місця учня, які не міняють сторінку: автозбереження
 * відповіді й фото розвʼязку. Це JSON-ендпоїнти (не візити Inertia) — інакше
 * кожне натискання клавіші перечитувало б props і збивало набране.
 *
 * Помилка — `Error` з українським `message`, `errors` (поле → [текст]) і `status`.
 */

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
