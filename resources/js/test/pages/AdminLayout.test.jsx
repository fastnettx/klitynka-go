// @vitest-environment jsdom
import { render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { AdminLayout } from '@/layouts/AdminLayout';
import { AppLayout } from '@/layouts/AppLayout';
import { resetInertia, setPage } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const ADMIN = {
    user: { id: 1, name: 'Адмін', email: 'admin@example.com' },
    roles: ['admin'],
    permissions: ['users.view'],
};

const NAV = [
    { key: 'lesson-requests', label: 'Заявки на заняття', href: '/admin/lesson-requests', badge: 3, group: null },
    {
        key: 'teacher-applications',
        label: 'Заявки викладачів',
        href: '/admin/teacher-applications',
        badge: null,
        group: null,
    },
    { key: 'users', label: 'Користувачі', href: '/admin/users', badge: null, group: null },
    { key: 'roles', label: 'Ролі', href: '/admin/roles', badge: null, group: 'Доступ' },
    { key: 'permissions', label: 'Права', href: '/admin/permissions', badge: null, group: 'Доступ' },
];

function renderWith(Layout) {
    return render(
        <ToastProvider>
            <Layout title="Сторінка">
                <p>Вміст</p>
            </Layout>
        </ToastProvider>,
    );
}

const mainMenu = () => screen.getAllByRole('navigation', { name: 'Головне меню' })[0];

describe('AdminLayout', () => {
    beforeEach(() => resetInertia());

    it('показує лише розділи з admin.nav, лічильник і дорогу до кабінету', () => {
        setPage({ url: '/admin/users', props: { auth: ADMIN, admin: { nav: NAV, can: {} } } });
        renderWith(AdminLayout);

        const menu = mainMenu();
        const links = within(menu).getAllByRole('link');

        expect(links.map((link) => link.getAttribute('href'))).toEqual([
            '/admin/lesson-requests',
            '/admin/teacher-applications',
            '/admin/users',
            '/admin/roles',
            '/admin/permissions',
            '/dashboard',
        ]);
        expect(within(menu).getByRole('link', { name: /Заявки на заняття.*3 нові/ }).textContent).toContain('3');
        expect(within(menu).getByRole('link', { name: 'Заявки викладачів' }).textContent).not.toMatch(/\d/);
        expect(within(menu).getByRole('link', { name: 'Користувачі' }).getAttribute('aria-current')).toBe('page');
        expect(within(menu).getByRole('link', { name: 'До кабінету' })).toBeTruthy();
        expect(screen.getByText('Вміст')).toBeTruthy();
    });

    it('«Доступ» — окрема група з заголовком', () => {
        setPage({ url: '/admin/roles', props: { auth: ADMIN, admin: { nav: NAV, can: {} } } });
        renderWith(AdminLayout);

        const group = within(mainMenu()).getByRole('list', { name: 'Доступ' });

        expect(
            within(group)
                .getAllByRole('link')
                .map((link) => link.textContent),
        ).toEqual(['Ролі', 'Права']);
    });

    it('без права на розділ пункту немає', () => {
        setPage({ url: '/admin/users', props: { auth: ADMIN, admin: { nav: [NAV[2]], can: {} } } });
        renderWith(AdminLayout);

        const menu = mainMenu();
        expect(within(menu).queryByRole('link', { name: /Заявки/ })).toBeNull();
        expect(within(menu).queryByRole('list', { name: 'Доступ' })).toBeNull();
    });

    it('біля логотипа видно, що це адмінка', () => {
        setPage({ url: '/admin/users', props: { auth: ADMIN, admin: { nav: NAV, can: {} } } });
        renderWith(AdminLayout);

        expect(screen.getAllByRole('link', { name: 'Клітинка — адмінка' }).length).toBeGreaterThan(0);
    });
});

describe('AppLayout: посилання на адмінку', () => {
    beforeEach(() => resetInertia());

    it('є, коли сервер дозволяє (admin_access)', () => {
        setPage({ url: '/courses', props: { auth: ADMIN, admin_access: true } });
        renderWith(AppLayout);

        expect(within(mainMenu()).getByRole('link', { name: 'Адмінка' }).getAttribute('href')).toBe('/admin');
    });

    it('немає без admin_access, навіть із правом на заявки', () => {
        setPage({
            url: '/courses',
            props: { auth: { ...ADMIN, permissions: ['teacher-applications.view'] }, admin_access: false },
        });
        renderWith(AppLayout);

        expect(within(mainMenu()).queryByRole('link', { name: 'Адмінка' })).toBeNull();
        expect(within(mainMenu()).queryByRole('link', { name: 'Заявки викладачів' })).toBeNull();
    });
});
