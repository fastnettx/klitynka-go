import { jsonRequest } from '@/utils/jsonRequest';

/**
 * Новий коментар до роботи (JSON-ендпоїнт, не візит Inertia: сторінка й
 * набране в інших полях лишаються). `problemId` null — до всієї роботи.
 * Відповідь — створений коментар (201). Ліміт — 20 на хвилину (429).
 */
export function addComment(submissionId, body, problemId = null) {
    return jsonRequest(`/submissions/${submissionId}/comments`, {
        method: 'POST',
        body: { body, problem_id: problemId },
    });
}
