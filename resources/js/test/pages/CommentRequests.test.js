// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { addComment } from '@/components/CommentThread/commentRequests';

function respond(status, body) {
    return Promise.resolve({
        ok: status >= 200 && status < 300,
        status,
        json: () => (body === undefined ? Promise.reject(new Error('no body')) : Promise.resolve(body)),
    });
}

describe('addComment', () => {
    beforeEach(() => {
        document.cookie = 'XSRF-TOKEN=abc%3D%3D';
        vi.stubGlobal('fetch', vi.fn());
    });

    afterEach(() => {
        vi.unstubAllGlobals();
        document.cookie = 'XSRF-TOKEN=; expires=Thu, 01 Jan 1970 00:00:00 GMT';
    });

    it('надсилає JSON з токеном і повертає створений коментар', async () => {
        const comment = { id: 1, body: 'Перевірте знак.', problem_id: 11 };
        fetch.mockReturnValue(respond(201, comment));

        await expect(addComment(15, 'Перевірте знак.', 11)).resolves.toEqual(comment);

        const [url, init] = fetch.mock.calls[0];
        expect(url).toBe('/submissions/15/comments');
        expect(init.method).toBe('POST');
        expect(JSON.parse(init.body)).toEqual({ body: 'Перевірте знак.', problem_id: 11 });
        expect(init.headers).toMatchObject({ 'Content-Type': 'application/json', 'X-XSRF-TOKEN': 'abc==' });
    });

    it('коментар до всієї роботи — problem_id null', async () => {
        fetch.mockReturnValue(respond(201, { id: 2 }));

        await addComment(15, 'Дякую');

        expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({ body: 'Дякую', problem_id: null });
    });

    it('ліміт (429) — зрозуміле повідомлення українською', async () => {
        fetch.mockReturnValue(respond(429, { message: 'Too Many Attempts.' }));

        await expect(addComment(15, 'Ще один')).rejects.toMatchObject({
            message: 'Забагато спроб. Зачекайте хвилину й спробуйте ще раз.',
            status: 429,
        });
    });

    it('помилка поля з бекенду перекладається', async () => {
        fetch.mockReturnValue(
            respond(422, { errors: { submission: ['The course is archived. Comments are closed.'] } }),
        );

        await expect(addComment(15, 'Текст')).rejects.toMatchObject({
            message: 'Курс в архіві — коментувати вже не можна.',
            status: 422,
        });
    });
});
