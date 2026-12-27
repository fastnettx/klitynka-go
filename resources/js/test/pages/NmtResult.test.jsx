// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { changeOf, NmtHistory, NmtHistoryCard } from '@/components/NmtHistory/NmtHistory';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Result from '@/pages/Nmt/Result';
import { resetInertia, setPage } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const problem = (id, overrides = {}) => ({
    problem_id: id,
    points: 1,
    statement: `Умова ${id}`,
    answer_type: 'number',
    options: null,
    rows: null,
    value: '5',
    result: 'correct',
    earned: 1,
    topic_name: 'Числа',
    correct_answer: { value: '5', tolerance: 0 },
    solution: null,
    ...overrides,
});

const result = (overrides = {}) => ({
    id: 7,
    test: { id: 3, title: 'Демо', year: 2026, kind: 'full', duration_minutes: 60 },
    is_available: true,
    finished_at: '2026-12-27T10:00:00Z',
    score: 1,
    max_score: 2,
    scaled_score: 150,
    pass_score: 1,
    topics: [
        { id: 1, name: 'Числа', score: 1, max_score: 1 },
        { id: 2, name: 'Функції', score: 0, max_score: 1 },
    ],
    review: [{ id: 2, name: 'Функції', test_id: 9 }],
    problems: [problem(1), problem(2, { value: null, result: 'incorrect', earned: 0, solution: 'Бо так' })],
    ...overrides,
});

const attempt = (overrides = {}) => ({
    id: 7,
    test_id: 3,
    title: 'Демо',
    year: 2026,
    kind: 'full',
    finished_at: '2026-12-27T10:00:00Z',
    score: 10,
    max_score: 32,
    has_scale: true,
    scaled_score: 150,
    previous_score: null,
    previous_scaled: null,
    ...overrides,
});

const renderPage = (page) => render(<ToastProvider>{page}</ToastProvider>);

describe('Результат НМТ', () => {
    beforeEach(() => {
        resetInertia();
        setPage({ url: '/nmt/attempts/7', props: { auth: { user: null } } });
    });

    it('показує лише помилки, а решту — за прапорцем', () => {
        renderPage(<Result figures={{}} guest result={result()} />);

        expect(screen.queryByText('Умова 1')).toBeNull();
        const mistake = within(screen.getByRole('article', { name: 'Задача 2' }));
        expect(mistake.getByText('Без відповіді')).toBeTruthy();
        expect(mistake.getByText('Неправильно')).toBeTruthy();
        expect(mistake.getByText('Бо так')).toBeTruthy();

        fireEvent.click(screen.getByRole('checkbox', { name: /Лише помилки/ }));
        expect(screen.getByText('Умова 1')).toBeTruthy();
    });

    it('радить слабку тему з тестом; гостю — пробне заняття, а не історію', () => {
        renderPage(<Result figures={{}} guest result={result()} />);

        expect(screen.getByRole('progressbar', { name: 'Функції: 0 з 1' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'пройти тест за темою' }).getAttribute('href')).toBe('/nmt/tests/9');
        expect(screen.getByRole('link', { name: 'Записатися на пробне заняття' })).toBeTruthy();
        expect(screen.queryByRole('link', { name: 'Мої спроби' })).toBeNull();
    });

    it('без помилок показує всі задачі', () => {
        renderPage(<Result figures={{}} guest={false} result={result({ problems: [problem(1)], review: [] })} />);

        expect(screen.getByText('Умова 1')).toBeTruthy();
        expect(screen.queryByRole('checkbox')).toBeNull();
        expect(screen.queryByText('Що повторити')).toBeNull();
    });
});

describe('Історія НМТ', () => {
    it('різниця — за шкалою, а без неї — у тестових балах', () => {
        expect(changeOf(attempt())).toBeNull();
        expect(changeOf(attempt({ previous_score: 12, previous_scaled: 162 }))).toEqual({
            label: 'За шкалою',
            value: -12,
        });
        expect(changeOf(attempt({ previous_score: 4 }))).toEqual({ label: 'Тестові бали', value: 6 });
        expect(changeOf(attempt({ scaled_score: null, score: 3, previous_score: 3 })).value).toBe(0);
    });

    it('посилання на розбір — лише учневі', () => {
        const { unmount } = render(<NmtHistory attempts={[attempt()]} linked />);
        expect(screen.getByRole('link', { name: 'Демо' }).getAttribute('href')).toBe('/nmt/attempts/7');
        unmount();

        const { container, rerender } = render(<NmtHistoryCard attempts={[attempt({ scaled_score: null })]} />);
        expect(screen.queryByRole('link')).toBeNull();
        expect(screen.getByText('Поріг не подолано')).toBeTruthy();

        rerender(<NmtHistoryCard attempts={null} />);
        expect(container.innerHTML).toBe('');
    });
});
