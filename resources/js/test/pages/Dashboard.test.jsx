// @vitest-environment jsdom
import { render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Dashboard from '@/pages/Dashboard';
import { TodayView } from '@/pages/Dashboard/partials/TodayView';
import { resetInertia, setPage } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const NOW = new Date('2026-12-06T10:00:00Z');

function item(overrides = {}) {
    return {
        id: 1,
        status: 'assigned',
        attempt: 1,
        is_late: false,
        is_missed: false,
        is_own: true,
        accepts_work: true,
        submitted_at: null,
        graded_at: null,
        score: null,
        max_score: null,
        percent: null,
        grade_12: null,
        ...overrides,
        assignment: {
            id: 1,
            title: 'Завдання',
            kind: 'homework',
            status: 'published',
            due_at: '2026-12-08T16:00:00Z',
            allow_late: false,
            problems_count: 3,
            course: { id: 1, title: 'Алгебра 8 клас', subject: 'algebra', status: 'active' },
            topic: { id: 1, title: 'Дроби' },
            ...overrides.assignment,
        },
    };
}

describe('TodayView', () => {
    it('показує завдання в порядку сервера з дедлайнами й статусами', () => {
        render(
            <TodayView
                now={NOW}
                todo={{
                    active: [
                        // Повернена робота — нова спроба в роботі; дедлайн на неї не діє.
                        item({
                            id: 1,
                            status: 'in_progress',
                            attempt: 2,
                            assignment: { title: 'Повернуте', due_at: '2026-12-01T16:00:00Z' },
                        }),
                        item({
                            id: 2,
                            status: 'in_progress',
                            assignment: { title: 'Почате', allow_late: true, due_at: '2026-12-05T16:00:00Z' },
                        }),
                        item({ id: 3, assignment: { title: 'Без строку', due_at: null, problems_count: 1 } }),
                        item({
                            id: 4,
                            is_missed: true,
                            accepts_work: false,
                            assignment: { title: 'Пропущене', due_at: '2026-12-01T16:00:00Z' },
                        }),
                    ],
                    done: [],
                }}
            />,
        );

        const section = screen.getByRole('region', { name: 'Що зробити' });
        const links = within(section).getAllByRole('link');
        expect(links.map((link) => link.textContent)).toEqual(['Повернуте', 'Почате', 'Без строку', 'Пропущене']);
        expect(links[0].getAttribute('href')).toBe('/submissions/1');

        expect(screen.getByText('на доопрацюванні — здайте, коли виправите')).toBeTruthy();
        expect(screen.getByText(/^прострочено, здати ще можна/)).toBeTruthy();
        expect(screen.getByText('без дедлайну')).toBeTruthy();
        expect(screen.getByText(/^дедлайн минув/)).toBeTruthy();
        expect(screen.getByText('1 задача')).toBeTruthy();
        expect(screen.getByText('Пропущено')).toBeTruthy();
        expect(screen.getByText('Повернуто')).toBeTruthy();
        expect(screen.queryByRole('region', { name: 'Нещодавно здані' })).toBeNull();
    });

    it('показує нещодавно здані з оцінкою', () => {
        render(
            <TodayView
                now={NOW}
                todo={{
                    active: [],
                    done: [
                        item({
                            id: 7,
                            status: 'graded',
                            score: 9,
                            max_score: 12,
                            percent: 75,
                            grade_12: 8,
                            assignment: { title: 'Оцінене' },
                        }),
                        item({ id: 8, status: 'submitted', assignment: { title: 'Чекає перевірки' } }),
                    ],
                }}
            />,
        );

        expect(screen.getByText('Усе здано. Нові завдання зʼявляться тут.')).toBeTruthy();
        const done = screen.getByRole('region', { name: 'Нещодавно здані' });
        expect(within(done).getByRole('img', { name: /9 з 12 балів, 75%, оцінка 8/ })).toBeTruthy();
        expect(within(done).getByText('Здано')).toBeTruthy();
    });

    it('порожній стан підказує приєднатися до курсу', () => {
        render(<TodayView now={NOW} todo={{ active: [], done: [] }} />);

        expect(screen.getByText('Завдань поки немає')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Приєднатися до курсу' }).getAttribute('href')).toBe('/join');
    });
});

describe('Кабінет', () => {
    beforeEach(() => resetInertia());

    const renderDashboard = (roles, props = {}) => {
        setPage({
            url: '/dashboard',
            props: { auth: { user: { id: 5, name: 'Олена', email: 'olena@example.com' }, roles, permissions: [] } },
        });

        return render(
            <ToastProvider>
                <Dashboard {...props} />
            </ToastProvider>,
        );
    };

    it('учень бачить «Сьогодні» зі своїми завданнями', () => {
        renderDashboard(['student'], { todo: { active: [item({ assignment: { title: 'Дроби, ДЗ 1' } })], done: [] } });

        expect(screen.getByRole('heading', { name: 'Вітаємо, Олена!', level: 1 })).toBeTruthy();
        expect(screen.getByText('Сьогодні', { selector: 'p.eyebrow' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Дроби, ДЗ 1' }).getAttribute('href')).toBe('/submissions/1');
    });

    it('викладач бачить головну, а не завдання учня', () => {
        renderDashboard(['teacher'], { todo: { active: [], done: [] } });

        expect(screen.getByText('Головна', { selector: 'p.eyebrow' })).toBeTruthy();
        expect(screen.queryByText('Завдань поки немає')).toBeNull();
    });

    it('батьки без ролі учня не бачать списку завдань', () => {
        renderDashboard(['parent'], { todo: { active: [], done: [] } });

        expect(screen.queryByRole('region', { name: 'Що зробити' })).toBeNull();
        expect(screen.queryByText('Завдань поки немає')).toBeNull();
    });
});
