// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Queue from '@/pages/Reviews/Queue';
import { resetInertia, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const TEACHER = { user: { id: 2, name: 'Наталія', email: 't@example.com' }, roles: ['teacher'], permissions: [] };

const card = (id, status, overrides = {}) => ({
    id,
    status,
    attempt: 1,
    is_late: false,
    submitted_at: '2026-12-05T10:00:00Z',
    graded_at: status === 'submitted' ? null : '2026-12-05T12:00:00Z',
    score: status === 'submitted' ? null : 6,
    max_score: status === 'submitted' ? null : 10,
    percent: status === 'submitted' ? null : 60,
    grade_12: status === 'graded' ? 7 : null,
    unchecked_count: status === 'submitted' ? 1 : 0,
    student: { id: id + 100, name: `Учень ${id}`, group: { id: 1, name: '8-А', color: 'blue' } },
    assignment: { id: 3, title: 'Системи рівнянь', due_at: null },
    ...overrides,
});

const QUEUE = [
    card(1, 'submitted'),
    card(2, 'submitted', { student: { id: 202, name: 'Ірина Бондар', group: null }, is_late: true }),
    card(3, 'returned'),
    card(4, 'graded', { assignment: { id: 5, title: 'Дроби', due_at: null } }),
];

const OPTIONS = {
    groups: [{ id: 1, name: '8-А', color: 'blue' }],
    students: [
        { id: 202, name: 'Ірина Бондар', group: null },
        { id: 101, name: 'Учень 1', group: null },
    ],
    assignments: [
        { id: 5, title: 'Дроби', due_at: null },
        { id: 3, title: 'Системи рівнянь', due_at: null },
    ],
    has_individuals: true,
};

const COURSE = { id: 1, title: 'Алгебра 8 клас', status: 'active' };
const NO_FILTERS = { group: null, student: null, assignment: null };

function renderQueue({ url = '/courses/1/review', ...props } = {}) {
    setPage({ url, props: { auth: TEACHER } });

    return render(
        <ToastProvider>
            <Queue course={COURSE} filters={NO_FILTERS} options={OPTIONS} queue={QUEUE} {...props} />
        </ToastProvider>,
    );
}

const links = (region) =>
    within(region)
        .getAllByRole('link')
        .map((link) => link.textContent);

describe('Черга перевірки', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
        window.localStorage.clear();
    });

    it('розкладає здачі по колонках «Здано · Повернуто · Оцінено»', () => {
        renderQueue();

        const submitted = screen.getByRole('region', { name: /Здано/ });
        expect(links(submitted)).toEqual(['Учень 1', 'Ірина Бондар']);
        expect(within(submitted).getByText('із запізненням')).toBeTruthy();
        expect(within(submitted).getAllByText('чекає балів: 1')).toHaveLength(2);
        expect(within(submitted).getByRole('link', { name: 'Учень 1' }).getAttribute('href')).toBe('/review/1');
        expect(within(screen.getByRole('region', { name: /Повернуто/ })).getByText('Учень 3')).toBeTruthy();
        expect(
            within(screen.getByRole('region', { name: /Оцінено/ })).getByRole('img', { name: /оцінка 7/ }),
        ).toBeTruthy();
        expect(screen.getByText(/2 роботи чекають перевірки/)).toBeTruthy();
    });

    it('памʼятає власний порядок у колонці', () => {
        window.localStorage.setItem('klitynka:review-order:2:1', JSON.stringify({ submitted: [2, 1] }));
        renderQueue();

        const submitted = screen.getByRole('region', { name: /Здано/ });
        expect(links(submitted)).toEqual(['Ірина Бондар', 'Учень 1']);
        expect(within(submitted).getByRole('button', { name: 'Перемістити здачу 1: Ірина Бондар' })).toBeTruthy();
    });

    it('перемикається на список без запиту до сервера, і вигляд лишається в адресі', () => {
        renderQueue();

        fireEvent.click(screen.getByRole('tab', { name: 'Список' }));

        expect(screen.queryByRole('region', { name: /Здано/ })).toBeNull();
        expect(
            [...document.querySelectorAll('.queue-list-item')].map(
                (item) => within(item).getByRole('link').textContent,
            ),
        ).toEqual(['Учень 1', 'Ірина Бондар', 'Учень 3', 'Учень 4']);
        expect(visits).toHaveLength(0);
        expect(router.replace).toHaveBeenCalledWith(expect.objectContaining({ url: '/courses/1/review?view=list' }));
    });

    it('відкриває список, якщо він в адресі', () => {
        renderQueue({ url: '/courses/1/review?view=list' });

        expect(screen.getByRole('tab', { name: 'Список' }).getAttribute('aria-selected')).toBe('true');
        expect(screen.queryByRole('region', { name: /Здано/ })).toBeNull();
    });

    it('фільтр — візит Inertia з адресою; варіанти з усієї черги, за абеткою', () => {
        renderQueue({ url: '/courses/1/review?view=list' });

        const group = screen.getByLabelText('Група');
        expect(within(group).getByRole('option', { name: 'Індивідуальні учні' })).toBeTruthy();
        expect(
            within(screen.getByLabelText('Учень'))
                .getAllByRole('option')
                .map((option) => option.textContent),
        ).toEqual(['Усі учні', 'Ірина Бондар', 'Учень 1']);

        fireEvent.change(group, { target: { value: 'individual' } });

        expect(visits).toEqual([
            expect.objectContaining({ method: 'get', url: '/courses/1/review?group=individual&view=list' }),
        ]);
        expect(router.get).toHaveBeenCalledWith(
            expect.any(String),
            {},
            expect.objectContaining({ preserveState: true, replace: true }),
        );
    });

    it('посилання на роботу несе фільтри далі', () => {
        renderQueue({
            filters: { group: 'individual', student: null, assignment: null },
            queue: [QUEUE[1]],
            url: '/courses/1/review?group=individual',
        });

        const submitted = screen.getByRole('region', { name: /Здано/ });
        expect(links(submitted)).toEqual(['Ірина Бондар']);
        expect(within(submitted).getByRole('link', { name: 'Ірина Бондар' }).getAttribute('href')).toBe(
            '/review/2?group=individual',
        );
        expect(screen.getByLabelText('Група').value).toBe('individual');
        // Варіанти не зникають, коли фільтр уже обрано.
        expect(within(screen.getByLabelText('Завдання')).getByRole('option', { name: 'Дроби' })).toBeTruthy();
    });

    it('порожня черга пояснює, що буде далі', () => {
        renderQueue({ queue: [] });

        expect(screen.getByText('Поки нічого перевіряти')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Скинути фільтри' })).toBeNull();
    });

    it('порожній результат фільтра пропонує скинути його', () => {
        renderQueue({ filters: { ...NO_FILTERS, student: 999 }, queue: [], url: '/courses/1/review?student=999' });

        expect(screen.getByText('За цими фільтрами нічого немає')).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Скинути фільтри' }));

        expect(visits.at(-1)).toMatchObject({ method: 'get', url: '/courses/1/review' });
    });
});
