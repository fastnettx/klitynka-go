// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Index from '@/pages/Notifications/Index';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const STUDENT = { user: { id: 7, name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] };

const item = (id, event, data = {}, readAt = null) => ({
    id,
    event,
    read_at: readAt,
    created_at: '2026-12-05T10:00:00Z',
    data: {
        course: { id: 4, title: 'Алгебра 8' },
        assignment: { id: 9, title: 'Системи рівнянь', due_at: '2026-12-10T16:00:00Z' },
        submission_id: 12,
        audience: 'student',
        ...data,
    },
});

const page = (data, overrides = {}) => ({
    data,
    current_page: 1,
    last_page: 1,
    per_page: 20,
    total: data.length,
    ...overrides,
});

function renderIndex(props = {}) {
    return render(
        <ToastProvider>
            <Index filters={{ unread: false }} notifications={page([])} unread={0} {...props} />
        </ToastProvider>,
    );
}

describe('Сповіщення', () => {
    beforeEach(() => {
        resetInertia();
        setPage({ url: '/notifications', props: { auth: STUDENT } });
    });

    it('показує сповіщення, виділяє непрочитані й веде до здачі, позначивши прочитаним', () => {
        renderIndex({
            unread: 1,
            notifications: page([
                item('a', 'submission_graded', { grade_12: 9, percent: 77.8, score: 14, max_score: 18 }),
                item('b', 'assignment_issued', {}, '2026-12-05T11:00:00Z'),
            ]),
        });

        const links = screen.getAllByRole('link', { name: /Системи рівнянь/ });
        expect(links).toHaveLength(2);
        expect(within(links[0]).getByText('Роботу оцінено')).toBeTruthy();
        expect(within(links[0]).getByText('Непрочитане.')).toBeTruthy();
        expect(within(links[0]).getByRole('img', { name: /оцінка 9/ })).toBeTruthy();
        expect(within(links[1]).queryByText('Непрочитане.')).toBeNull();
        expect(links[0].getAttribute('href')).toBe('/submissions/12');

        fireEvent.click(links[0]);

        expect(visits.map(({ method, url }) => [method, url])).toEqual([
            ['post', '/notifications/a/read'],
            ['get', '/submissions/12'],
        ]);
    });

    it('прочитане сповіщення відкривається без позначки', () => {
        renderIndex({
            notifications: page([item('b', 'comment_added', { audience: 'staff' }, '2026-12-05T11:00:00Z')]),
        });

        const link = screen.getByRole('link', { name: /Новий коментар/ });
        expect(link.getAttribute('href')).toBe('/review/12');

        fireEvent.click(link);

        expect(visits.map(({ method, url }) => [method, url])).toEqual([['get', '/review/12']]);
    });

    it('«Позначити все прочитаним» — лише коли є непрочитані', () => {
        const { unmount } = renderIndex({ unread: 2, notifications: page([item('a', 'deadline_soon')]) });

        fireEvent.click(screen.getByRole('button', { name: 'Позначити все прочитаним' }));
        expect(visits[0]).toMatchObject({ method: 'post', url: '/notifications/read-all' });
        unmount();

        renderIndex({ notifications: page([item('a', 'deadline_soon', {}, '2026-12-05T11:00:00Z')]) });
        expect(screen.queryByRole('button', { name: 'Позначити все прочитаним' })).toBeNull();
    });

    it('фільтр «Непрочитані» — в адресі, сторінки його зберігають', () => {
        const { unmount } = renderIndex({ unread: 25, notifications: page([item('a', 'deadline_soon')]) });

        expect(screen.getByRole('button', { name: 'Усі' }).getAttribute('aria-pressed')).toBe('true');
        fireEvent.click(screen.getByRole('button', { name: 'Непрочитані · 25' }));
        expect(visits[0]).toMatchObject({ method: 'get', url: '/notifications?filter=unread' });
        unmount();

        renderIndex({
            filters: { unread: true },
            unread: 25,
            notifications: page([item('a', 'deadline_soon')], { current_page: 2, last_page: 3, total: 45 }),
        });

        expect(screen.getByRole('button', { name: 'Непрочитані · 25' }).getAttribute('aria-pressed')).toBe('true');
        const pager = screen.getByRole('navigation', { name: 'Сторінки' });
        expect(within(pager).getByText('Сторінка 2 з 3')).toBeTruthy();
        expect(within(pager).getByRole('link', { name: 'Назад' }).getAttribute('href')).toBe(
            '/notifications?filter=unread',
        );
        expect(within(pager).getByRole('link', { name: 'Далі' }).getAttribute('href')).toBe(
            '/notifications?filter=unread&page=3',
        );

        fireEvent.click(screen.getByRole('button', { name: 'Усі' }));
        expect(visits[1]).toMatchObject({ method: 'get', url: '/notifications' });
    });

    it('повернення на доопрацювання й привʼязка батьків описані словами', () => {
        renderIndex({
            unread: 1,
            notifications: page([
                item('c', 'submission_returned', { attempt: 2 }, '2026-12-05T11:00:00Z'),
                {
                    id: 'd',
                    event: 'parent_linked',
                    read_at: null,
                    created_at: '2026-12-05T10:00:00Z',
                    data: { parent: { id: 30, name: 'Ірина Коваль', email: 'iryna@example.com' } },
                },
            ]),
        });

        expect(screen.getByText(/другу спробу/)).toBeTruthy();
        const parentLink = screen.getByRole('link', { name: /Привʼязано батьків/ });
        expect(parentLink.getAttribute('href')).toBe('/profile#parents');
        expect(within(parentLink).getByText(/Ірина Коваль \(iryna@example.com\)/)).toBeTruthy();
    });

    it('порожньо — пояснює, що тут буде; у фільтрі — що все прочитано', () => {
        const { unmount } = renderIndex();

        expect(screen.getByText('Сповіщень поки немає')).toBeTruthy();
        expect(screen.queryByRole('navigation', { name: 'Сторінки' })).toBeNull();
        expect(screen.getByRole('link', { name: 'профілі' }).getAttribute('href')).toBe('/profile#notifications');
        unmount();

        renderIndex({ filters: { unread: true } });

        expect(screen.getByText('Непрочитаних немає')).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Показати всі' }));
        expect(visits[0]).toMatchObject({ method: 'get', url: '/notifications' });
    });
});
