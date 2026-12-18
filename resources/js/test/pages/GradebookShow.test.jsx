// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Gradebook/Show';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const TEACHER = { user: { id: 2, name: 'Наталія', email: 't@example.com' }, roles: ['teacher'], permissions: [] };

const cell = (overrides) => ({
    status: 'graded',
    submission_id: null,
    attempt: 1,
    is_late: false,
    score: null,
    max_score: null,
    percent: null,
    grade_12: null,
    ...overrides,
});

const BOOK = {
    assignments: [
        {
            id: 3,
            title: 'Дроби',
            kind: 'homework',
            status: 'published',
            due_at: '2026-12-10T16:00:00Z',
            topic: null,
            max_points: 10,
        },
        { id: 4, title: 'Рівняння', kind: 'homework', status: 'published', due_at: null, topic: null, max_points: 18 },
    ],
    students: [
        {
            id: 11,
            name: 'Андрій Бойко',
            group: { id: 1, name: '8-А', color: 'blue' },
            cells: [
                cell({ submission_id: 31, score: 9, max_score: 10, percent: 90, grade_12: 11, is_late: true }),
                cell({ status: 'missing' }),
            ],
            average: { score: 9, max_score: 10, percent: 90, grade_12: 11, count: 1 },
        },
        {
            id: 12,
            name: 'Віра Гнатюк',
            group: null,
            cells: [
                cell({
                    status: 'returned',
                    attempt: 2,
                    submission_id: 32,
                    score: 2,
                    max_score: 10,
                    percent: 20,
                    grade_12: 2,
                }),
                null,
            ],
            average: null,
        },
    ],
};

const GROUPS = [
    { id: 1, name: '8-А', color: 'blue', is_archived: false },
    { id: 2, name: 'Старий', color: 'green', is_archived: true },
];

function renderBook(props = {}) {
    setPage({ url: '/courses/1/gradebook', props: { auth: TEACHER } });

    return render(
        <ToastProvider>
            <Show
                can={{ manageGradingScale: true, viewIndividuals: true }}
                course={{ id: 1, title: 'Алгебра 8', status: 'active' }}
                filters={{ group: null }}
                gradebook={BOOK}
                groups={GROUPS}
                {...props}
            />
        </ToastProvider>,
    );
}

describe('Журнал', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
    });

    it('показує оцінки в клітинках, бали в підказці й середню', () => {
        renderBook();

        const table = screen.getByRole('table');
        expect(
            within(table)
                .getAllByRole('columnheader')
                .map((header) => header.querySelector('.gradebook-head-title')?.textContent ?? header.textContent),
        ).toEqual(['Учень', 'Дроби', 'Рівняння', 'Середня']);

        const graded = within(table).getByRole('link', { name: /Андрій Бойко, «Дроби»/ });
        expect(graded.getAttribute('href')).toBe('/review/31');
        expect(graded.getAttribute('title')).toBe('Оцінка 11 · 9 з 10 балів, 90% · здано із запізненням');
        expect(graded.textContent).toContain('11');

        expect(within(table).getByRole('img', { name: /Андрій Бойко, «Рівняння»: Пропущено/ }).textContent).toBe(
            'пропущено',
        );
        expect(
            within(table).getByRole('link', { name: /Віра Гнатюк, «Дроби»: Оцінка 2 .* на доопрацюванні/ }),
        ).toBeTruthy();
        expect(within(table).getByRole('img', { name: /Віра Гнатюк, «Рівняння»: Не видано/ })).toBeTruthy();
        expect(within(table).getByRole('img', { name: 'Середня 11 · 9 з 10 балів, 90% · завдань: 1' })).toBeTruthy();
        expect(within(table).getByRole('link', { name: 'Андрій Бойко' }).getAttribute('href')).toBe(
            '/courses/1/students/11',
        );
    });

    it('перемикає групу через адресу, а CSV — посилання з тим самим фільтром', () => {
        renderBook({ filters: { group: '1' } });

        const select = screen.getByLabelText('Кого показати');
        expect(
            within(select)
                .getAllByRole('option')
                .map((option) => option.textContent),
        ).toEqual(['Усі учні', '8-А', 'Старий (архів)', 'Індивідуальні']);
        expect(select.value).toBe('1');

        const csv = screen.getByRole('link', { name: 'Завантажити CSV' });
        expect(csv.getAttribute('href')).toBe('/courses/1/gradebook/export?group=1');
        expect(csv.hasAttribute('download')).toBe(true);

        fireEvent.change(select, { target: { value: 'individual' } });
        expect(visits).toEqual([
            expect.objectContaining({ method: 'get', url: '/courses/1/gradebook?group=individual' }),
        ]);

        fireEvent.change(select, { target: { value: '' } });
        expect(visits.at(-1).url).toBe('/courses/1/gradebook');
    });

    it('без права на індивідуальних учнів пункту «Індивідуальні» немає', () => {
        renderBook({ can: { viewIndividuals: false } });

        expect(screen.queryByRole('option', { name: 'Індивідуальні' })).toBeNull();
    });

    it('підказує, що робити, коли завдань ще немає', () => {
        renderBook({ gradebook: { assignments: [], students: BOOK.students } });

        expect(screen.getByText('Завдань ще немає')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Нове завдання' }).getAttribute('href')).toBe(
            '/courses/1/assignments/new',
        );
        const csv = screen.getByRole('link', { name: 'Завантажити CSV' });
        expect(csv.getAttribute('aria-disabled')).toBe('true');
        expect(csv.hasAttribute('href')).toBe(false);
    });

    it('порожній журнал групи пояснює, звідки візьмуться учні', () => {
        renderBook({ filters: { group: '2' }, gradebook: { assignments: BOOK.assignments, students: [] } });

        expect(screen.getByText('У цій групі поки немає учнів')).toBeTruthy();
        expect(screen.queryByRole('table')).toBeNull();
    });
});
