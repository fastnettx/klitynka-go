// @vitest-environment jsdom
import { fireEvent, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Groups from '@/pages/Admin/Groups/Index';
import Permissions from '@/pages/Admin/Permissions/Index';
import Roles from '@/pages/Admin/Roles/Index';
import { paginate, renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

describe('Адмінка: групи', () => {
    beforeEach(() => {
        resetInertia();
        setAdminPage('/admin/groups', {});
    });

    it('лише перегляд, фільтри «В архіві» й «Курс»', () => {
        renderPage(Groups, {
            courses: [{ value: 4, label: 'Алгебра 8' }],
            filters: { search: null, archived: true, course: 4 },
            items: paginate([
                {
                    id: 1,
                    name: '8-А',
                    course: { title: 'Алгебра 8' },
                    students_count: 14,
                    is_archived: true,
                    created_at: '2026-12-05T10:00:00Z',
                },
            ]),
            sort: { column: 'name', direction: 'asc' },
        });

        const row = screen.getAllByRole('row')[1];
        expect(within(row).getByText('Так')).toBeTruthy();
        expect(within(row).queryByRole('button')).toBeNull();
        expect(screen.getByRole('combobox', { name: 'В архіві' }).value).toBe('1');
        expect(screen.getByRole('combobox', { name: 'Курс' }).value).toBe('4');

        fireEvent.change(screen.getByRole('combobox', { name: 'В архіві' }), { target: { value: '0' } });
        expect(visits.at(-1)).toMatchObject({ url: '/admin/groups', data: { archived: '0' } });
    });
});

describe('Адмінка: ролі й права', () => {
    beforeEach(() => resetInertia());

    it('ролі: підпис, системна назва, права або «Лише права в курсах»', () => {
        setAdminPage('/admin/roles', {});
        renderPage(Roles, {
            items: [
                { name: 'admin', label: 'Адміністратор', users_count: 1, permissions: ['users.view'] },
                { name: 'student', label: 'Учень', users_count: 30, permissions: [] },
            ],
        });

        expect(screen.getByText('Адміністратор')).toBeTruthy();
        expect(screen.getByText('users.view')).toBeTruthy();
        expect(screen.getByText('Лише права в курсах')).toBeTruthy();
        expect(screen.queryByRole('searchbox')).toBeNull();
    });

    it('права: ролі підписами й пошук', () => {
        setAdminPage('/admin/permissions', {});
        renderPage(Permissions, {
            filters: { search: null },
            items: [{ name: 'users.view', roles: [{ name: 'admin', label: 'Адміністратор' }] }],
        });

        expect(screen.getByText('users.view')).toBeTruthy();
        expect(screen.getByText('Адміністратор')).toBeTruthy();
        expect(screen.getByRole('searchbox', { name: 'Пошук за назвою' })).toBeTruthy();
    });
});
