// @vitest-environment jsdom
import { router } from '@inertiajs/react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Attempt from '@/pages/Nmt/Attempt';
import { formatLeft } from '@/pages/Nmt/partials/countdown';
import { jsonRequest } from '@/utils/jsonRequest';

vi.mock('mathlive', () => ({ MathfieldElement: {} }));
vi.mock('@/utils/jsonRequest', () => ({ jsonRequest: vi.fn(() => Promise.resolve(null)) }));
vi.mock('@/pages/Nmt/partials/NmtLayout', () => ({ NmtLayout: ({ children }) => children }));
vi.mock('@inertiajs/react', () => ({
    router: { post: vi.fn(), reload: vi.fn() },
    Link: ({ children, href }) => <a href={href}>{children}</a>,
}));

let loads = 0;

const attempt = (overrides = {}) => ({
    id: 7,
    loaded_at: (loads += 1),
    seconds_left: 3600,
    test: { id: 1, title: 'Тест 1', year: 2026, kind: 'full', duration_minutes: 60 },
    problems: [
        {
            problem_id: 11,
            points: 1,
            statement: 'Перша умова',
            answer_type: 'choice',
            options: ['так', 'ні'],
            rows: null,
            value: null,
        },
        {
            problem_id: 12,
            points: 2,
            statement: 'Друга умова',
            answer_type: 'number',
            options: null,
            rows: null,
            value: '5',
        },
    ],
    ...overrides,
});

const flush = (ms = 0) => act(() => vi.advanceTimersByTimeAsync(ms));

describe('проходження тесту НМТ', () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.clearAllMocks();
        jsonRequest.mockImplementation(() => Promise.resolve(null));
        router.post.mockImplementation((url, data, options) => options.onSuccess());
    });
    afterEach(() => vi.useRealTimers());

    it('показує одну задачу, зберігає відповідь і відмічає її в навігаторі', async () => {
        render(<Attempt attempt={attempt()} figures={{}} />);
        expect(screen.getByText('Перша умова')).toBeTruthy();
        expect(screen.queryByText('Друга умова')).toBeNull();
        expect(screen.getByText('Відповіли на 1 з 2')).toBeTruthy();

        fireEvent.click(screen.getAllByRole('radio')[1]);
        await flush(10);
        expect(jsonRequest).toHaveBeenCalledWith(
            '/nmt/attempts/7/answers/11',
            expect.objectContaining({ method: 'PUT', body: { value: 1 } }),
        );

        fireEvent.click(screen.getByRole('button', { name: 'Задача 2, є відповідь' }));
        expect(screen.getByText('Друга умова')).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Задача 1, є відповідь' }));
        expect(screen.getAllByRole('radio')[1].checked).toBe(true);
    });

    it('перед завершенням називає задачі без відповіді', async () => {
        render(<Attempt attempt={attempt()} figures={{}} />);
        fireEvent.click(screen.getByRole('button', { name: 'Завершити тест' }));
        await flush();
        expect(screen.getByRole('dialog').textContent).toContain('Без відповіді: 1.');
        expect(router.post).not.toHaveBeenCalled();
    });

    it('коли час вийшов, досилає набране й завершує сам — один раз', async () => {
        render(<Attempt attempt={attempt({ seconds_left: 301 })} figures={{}} />);
        expect(screen.queryByText(/менше 5 хвилин/)).toBeNull();
        await flush(2000);
        expect(screen.getByText(/менше 5 хвилин/)).toBeTruthy();

        await flush(298_600);
        fireEvent.click(screen.getByRole('button', { name: 'Задача 2, є відповідь' }));
        fireEvent.change(screen.getByRole('textbox'), { target: { value: '42' } });
        await flush(5000);
        expect(jsonRequest).toHaveBeenLastCalledWith(
            '/nmt/attempts/7/answers/12',
            expect.objectContaining({ body: { value: '42' } }),
        );
        expect(router.post).toHaveBeenCalledTimes(1);
        expect(router.post.mock.calls[0][0]).toBe('/nmt/attempts/7/finish');
        expect(router.post.mock.calls[0][1]).toEqual({ time_up: true });
    });

    it('спробу закрито на сервері — перечитує сторінку', async () => {
        jsonRequest.mockImplementation(() =>
            Promise.reject(Object.assign(new Error('Час вийшов.'), { errors: { attempt: ['Час вийшов.'] } })),
        );
        render(<Attempt attempt={attempt()} figures={{}} />);
        fireEvent.click(screen.getAllByRole('radio')[0]);
        await flush(10);
        expect(router.reload).toHaveBeenCalled();
    });

    it('копію з історії браузера не показує, доки не прийде свіжа', async () => {
        const page = attempt({ loaded_at: 555, seconds_left: null });
        const first = render(<Attempt attempt={page} figures={{}} />);
        expect(router.reload).not.toHaveBeenCalled();
        first.unmount();

        // «Назад»: Inertia збирає сторінку з тих самих props.
        const { rerender } = render(<Attempt attempt={page} figures={{}} />);
        expect(router.reload).toHaveBeenCalledTimes(1);
        expect(screen.queryByText('Перша умова')).toBeNull();

        act(() => router.reload.mock.calls[0][0].onFinish());
        fireEvent.click(screen.getByRole('button', { name: 'Повторити' }));
        expect(router.reload).toHaveBeenCalledTimes(2);

        rerender(<Attempt attempt={{ ...page, loaded_at: 556 }} figures={{}} />);
        expect(screen.getByText('Перша умова')).toBeTruthy();
        expect(screen.getByText('Без таймера')).toBeTruthy();
        expect(router.reload).toHaveBeenCalledTimes(2);
    });

    it('час', () => {
        expect([formatLeft(3725), formatLeft(9), formatLeft(-1)]).toEqual(['62:05', '0:09', '0:00']);
    });
});
