// @vitest-environment jsdom
import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { useAutosave } from '@/pages/Submissions/partials/useAutosave';

describe('useAutosave', () => {
    beforeEach(() => {
        vi.useFakeTimers();
    });

    afterEach(() => {
        vi.useRealTimers();
    });

    it('зберігає лише останнє значення після паузи', async () => {
        const save = vi.fn().mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 500 }));

        act(() => {
            result.current.change(7, '0');
            result.current.change(7, '0,7');
            result.current.change(7, '0,75');
        });
        expect(result.current.status).toBe('saving');
        expect(save).not.toHaveBeenCalled();

        await act(async () => {
            await vi.advanceTimersByTimeAsync(500);
        });

        expect(save).toHaveBeenCalledTimes(1);
        expect(save).toHaveBeenCalledWith(7, '0,75', undefined);
        expect(result.current.status).toBe('saved');
    });

    it('зміна під час запиту йде наступним запитом, а не губиться', async () => {
        let finish;
        const save = vi
            .fn()
            .mockImplementationOnce(() => new Promise((resolve) => (finish = resolve)))
            .mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 0 }));

        await act(async () => {
            result.current.change(1, 'a');
            await vi.advanceTimersByTimeAsync(0);
        });
        act(() => {
            result.current.change(1, 'ab', 0);
        });
        await act(async () => {
            finish();
            await vi.advanceTimersByTimeAsync(0);
        });

        expect(save.mock.calls.map((call) => call[1])).toEqual(['a', 'ab']);
        expect(result.current.status).toBe('saved');
    });

    it('невдале збереження лишається в черзі й повторюється', async () => {
        const save = vi.fn().mockRejectedValueOnce(new Error('Немає звʼязку')).mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 0 }));

        await act(async () => {
            result.current.change(3, 'x');
            await vi.advanceTimersByTimeAsync(0);
        });
        expect(result.current.status).toBe('error');
        expect(result.current.error).toBe('Немає звʼязку');

        let saved;
        await act(async () => {
            saved = await result.current.retry();
        });

        expect(saved).toBe(true);
        expect(save).toHaveBeenLastCalledWith(3, 'x', undefined);
        expect(result.current.status).toBe('saved');
    });

    it('після вдалого збереження іншої задачі невдале повторюється, а не висить', async () => {
        const save = vi.fn().mockRejectedValueOnce(new Error('Немає звʼязку')).mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 0 }));

        await act(async () => {
            result.current.change(1, 'a');
            await vi.advanceTimersByTimeAsync(0);
        });
        expect(result.current.status).toBe('error');

        await act(async () => {
            result.current.change(2, 'b');
            await vi.advanceTimersByTimeAsync(0);
        });

        expect(save.mock.calls.map((call) => [call[0], call[1]])).toEqual([
            [1, 'a'],
            [2, 'b'],
            [1, 'a'],
        ]);
        expect(result.current.status).toBe('saved');
    });

    it('якщо повтор знову не вдався, показує помилку, а не «Зберігаємо…»', async () => {
        const save = vi.fn((key) => (key === 1 ? Promise.reject(new Error('Відповідь задовга.')) : Promise.resolve()));
        const { result } = renderHook(() => useAutosave(save, { delay: 0 }));

        await act(async () => {
            result.current.change(1, 'a');
            await vi.advanceTimersByTimeAsync(0);
        });
        await act(async () => {
            result.current.change(2, 'b');
            await vi.advanceTimersByTimeAsync(0);
        });

        expect(save).toHaveBeenCalledTimes(3);
        expect(result.current.status).toBe('error');
        expect(result.current.error).toBe('Відповідь задовга.');
    });

    it('flush шле все одразу, не чекаючи паузи', async () => {
        const save = vi.fn().mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 5000 }));

        act(() => {
            result.current.change(1, 'a');
            result.current.change(2, 'b');
        });

        let saved;
        await act(async () => {
            saved = await result.current.flush();
        });

        expect(saved).toBe(true);
        expect(save).toHaveBeenCalledTimes(2);
    });

    it('коли вкладку ховають, незбережене йде з keepalive', async () => {
        const save = vi.fn().mockResolvedValue(undefined);
        const { result } = renderHook(() => useAutosave(save, { delay: 5000 }));

        act(() => {
            result.current.change(4, '2x+2');
        });
        await act(async () => {
            window.dispatchEvent(new Event('pagehide'));
            await vi.advanceTimersByTimeAsync(0);
        });

        expect(save).toHaveBeenCalledWith(4, '2x+2', { keepalive: true });
    });
});
