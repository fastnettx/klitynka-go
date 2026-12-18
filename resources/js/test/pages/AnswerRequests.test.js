// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { deleteAnswerPhoto, saveAnswer, uploadAnswerPhoto } from '@/pages/Submissions/partials/answerRequests';

function respond(status, body) {
    return Promise.resolve({
        ok: status >= 200 && status < 300,
        status,
        json: () => (body === undefined ? Promise.reject(new Error('no body')) : Promise.resolve(body)),
    });
}

describe('answerRequests', () => {
    beforeEach(() => {
        document.cookie = 'XSRF-TOKEN=abc%3D%3D';
        vi.stubGlobal('fetch', vi.fn());
    });

    afterEach(() => {
        vi.unstubAllGlobals();
        document.cookie = 'XSRF-TOKEN=; expires=Thu, 01 Jan 1970 00:00:00 GMT';
    });

    it('зберігає відповідь PUT-запитом JSON з токеном із куки', async () => {
        fetch.mockReturnValue(respond(204));

        await expect(saveAnswer(15, 10, '0,75', { keepalive: true })).resolves.toBeNull();

        const [url, init] = fetch.mock.calls[0];
        expect(url).toBe('/submissions/15/answers/10');
        expect(init).toMatchObject({ method: 'PUT', credentials: 'same-origin', keepalive: true });
        expect(JSON.parse(init.body)).toEqual({ value: '0,75' });
        expect(init.headers).toMatchObject({
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-XSRF-TOKEN': 'abc==',
        });
    });

    it('фото йде multipart без ручного Content-Type і повертає вкладення', async () => {
        const photo = { id: 70, url: 'https://files.test/70.jpg' };
        fetch.mockReturnValue(respond(201, photo));

        const file = new File(['x'], 'a.jpg', { type: 'image/jpeg' });
        await expect(uploadAnswerPhoto(15, 12, file)).resolves.toEqual(photo);

        const [url, init] = fetch.mock.calls[0];
        expect(url).toBe('/submissions/15/answers/12/photos');
        expect(init.method).toBe('POST');
        expect(init.body.get('file')).toBeInstanceOf(File);
        expect(init.headers['Content-Type']).toBeUndefined();
    });

    it('видаляє фото DELETE-запитом', async () => {
        fetch.mockReturnValue(respond(204));

        await deleteAnswerPhoto(15, 12, 70);

        expect(fetch.mock.calls[0][0]).toBe('/submissions/15/answers/12/photos/70');
        expect(fetch.mock.calls[0][1].method).toBe('DELETE');
    });

    it('помилка валідації — українською, з полями', async () => {
        fetch.mockReturnValue(
            respond(422, {
                message: 'A problem can have at most 5 photos.',
                errors: { file: ['A problem can have at most 5 photos.'] },
            }),
        );

        const error = await uploadAnswerPhoto(15, 12, new File(['x'], 'a.jpg')).catch((caught) => caught);

        expect(error.message).toBe('До задачі можна додати не більше 5 фото.');
        expect(error.errors.file).toEqual(['До задачі можна додати не більше 5 фото.']);
        expect(error.status).toBe(422);
    });

    it('ліміт запитів і обрив звʼязку — зрозумілим текстом', async () => {
        fetch.mockReturnValueOnce(respond(429, { message: 'Too Many Attempts.' }));
        await expect(saveAnswer(15, 10, '1')).rejects.toThrow('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.');

        fetch.mockReturnValueOnce(Promise.reject(new TypeError('Failed to fetch')));
        await expect(saveAnswer(15, 10, '1')).rejects.toThrow(
            'Немає звʼязку з сервером. Перевірте інтернет і спробуйте ще раз.',
        );
    });
});
