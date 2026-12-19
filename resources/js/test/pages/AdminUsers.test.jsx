// @vitest-environment jsdom
import { fireEvent, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Form from '@/pages/Admin/Users/Form';
import Index from '@/pages/Admin/Users/Index';
import { paginate, renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, respondWith, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const ROLES = [
    { value: 'admin', label: 'Адміністратор' },
    { value: 'teacher', label: 'Викладач' },
    { value: 'student', label: 'Учень' },
];

const olena = {
    id: 5,
    name: 'Олена',
    email: 'olena@example.com',
    roles: ['teacher'],
    email_verified: true,
    is_active: true,
    created_at: '2026-12-05T10:00:00Z',
};

const ALL = { create: true, edit: true, activate: true, delete: true };

function renderIndex(can = ALL, rows = [olena]) {
    setAdminPage('/admin/users', can);

    return renderPage(Index, {
        can,
        filters: { search: null, role: null, verified: null, active: null },
        items: paginate(rows),
        roles: ROLES,
        sort: { column: 'created_at', direction: 'desc' },
    });
}

describe('Адмінка: користувачі — список', () => {
    beforeEach(() => resetInertia());

    it('показує ролі підписами, фільтри й дії за правами', () => {
        renderIndex();

        const row = screen.getByRole('row', { name: /Олена/ });
        expect(within(row).getByText('Викладач')).toBeTruthy();
        expect(within(row).getByRole('link', { name: 'Змінити' }).getAttribute('href')).toBe('/admin/users/5/edit');
        expect(within(row).getByRole('button', { name: 'Вимкнути' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Створити користувача' })).toBeTruthy();
        expect(screen.getByRole('combobox', { name: 'Роль' })).toBeTruthy();
        expect(screen.getByRole('combobox', { name: 'Пошта підтверджена' })).toBeTruthy();
        expect(screen.getByRole('combobox', { name: 'Активний' })).toBeTruthy();
    });

    it('без прав — без кнопок', () => {
        renderIndex({ create: false, edit: false, activate: false, delete: false });

        expect(screen.queryByRole('link', { name: 'Створити користувача' })).toBeNull();
        expect(screen.queryByRole('link', { name: 'Змінити' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Вимкнути' })).toBeNull();
    });

    it('вимкнення — після підтвердження з текстом Filament', () => {
        renderIndex();

        fireEvent.click(screen.getByRole('button', { name: 'Вимкнути' }));

        const dialog = screen.getByRole('dialog', { name: 'Вимкнути акаунт?' });
        expect(within(dialog).getByText(/одразу вийде з усіх пристроїв/)).toBeTruthy();
        expect(visits).toHaveLength(0);

        fireEvent.click(within(dialog).getByRole('button', { name: 'Вимкнути' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'post',
            url: '/admin/users/5/activation',
            data: { is_active: false },
        });
    });

    it('увімкнення вимкненого акаунта', () => {
        renderIndex(ALL, [{ ...olena, is_active: false }]);

        fireEvent.click(screen.getByRole('button', { name: 'Увімкнути' }));

        const dialog = screen.getByRole('dialog', { name: 'Увімкнути акаунт?' });
        expect(within(dialog).getByText('Людина знову зможе входити.')).toBeTruthy();

        fireEvent.click(within(dialog).getByRole('button', { name: 'Скасувати' }));
        expect(screen.queryByRole('dialog')).toBeNull();
        expect(visits).toHaveLength(0);
    });

    it('помилку сервера показує тостом українською', async () => {
        respondWith(() => ({ flash: { error: 'Свій акаунт вимкнути не можна' } }));
        renderIndex();

        fireEvent.click(screen.getByRole('button', { name: 'Вимкнути' }));
        fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Вимкнути' }));

        expect(await screen.findByText('Свій акаунт вимкнути не можна')).toBeTruthy();
    });
});

describe('Адмінка: користувачі — форма', () => {
    beforeEach(() => resetInertia());

    const editUser = {
        id: 5,
        name: 'Олена',
        email: 'olena@example.com',
        email_verified_at: '2026-12-01T09:00:00Z',
        roles: ['teacher'],
        is_active: true,
        is_self: false,
    };

    function renderForm(props) {
        setAdminPage('/admin/users/5/edit', props.can);

        return renderPage(Form, { roles: ROLES, ...props });
    }

    it('створення: пароль обовʼязковий, пошта вже підтверджена, ролі — з правом', () => {
        renderForm({ user: null, can: { roles: true } });

        expect(screen.getByLabelText('Пароль').required).toBe(true);
        expect(screen.getByLabelText('Пошту підтверджено').value).not.toBe('');

        fireEvent.change(screen.getByLabelText('Імʼя'), { target: { value: 'Петро' } });
        fireEvent.change(screen.getByLabelText('Пошта'), { target: { value: ' petro@example.com ' } });
        fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'secret123' } });
        fireEvent.click(screen.getByLabelText('Учень'));
        fireEvent.click(screen.getByRole('button', { name: 'Створити' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'post',
            url: '/admin/users',
            data: { name: 'Петро', email: 'petro@example.com', password: 'secret123', roles: ['student'] },
        });
        expect(visits.at(-1).data.email_verified_at).toMatch(/^\d{4}-\d{2}-\d{2}T/);
        // Сервер веде на редагування тієї ж форми: пароль не має лишитися в полі.
        expect(screen.getByLabelText('Пароль').value).toBe('');
    });

    it('редагування: порожній пароль лишає старий, ролі змінюються', () => {
        renderForm({ user: editUser, can: { profile: true, roles: true, delete: true, activate: true } });

        expect(screen.getByText('Залиште порожнім, щоб не змінювати.')).toBeTruthy();
        expect(screen.getByText('Викладачем людину зазвичай робить підтверджена заявка.')).toBeTruthy();

        fireEvent.click(screen.getByLabelText('Адміністратор'));
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'put',
            url: '/admin/users/5',
            data: { password: '', roles: ['teacher', 'admin'] },
        });
    });

    it('свої ролі змінити не можна', () => {
        renderForm({ user: { ...editUser, is_self: true }, can: { profile: true, roles: true } });

        expect(screen.getByText('Свої ролі змінити не можна: так легко втратити доступ до адмінки.')).toBeTruthy();
        expect(screen.getByLabelText('Викладач').closest('fieldset').disabled).toBe(true);
    });

    it('лише право на ролі: профіль недоступний, ролей без права не видно', () => {
        const { unmount } = renderForm({ user: editUser, can: { profile: false, roles: true } });

        expect(screen.getByLabelText('Імʼя').disabled).toBe(true);
        expect(screen.getByLabelText('Пароль').disabled).toBe(true);
        unmount();

        renderForm({ user: editUser, can: { profile: true, roles: false } });
        expect(screen.queryByRole('group', { name: 'Ролі' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Видалити' })).toBeNull();
    });

    it('помилки під полями — українською, і та, що вже українською з сервера', () => {
        respondWith(() => ({
            errors: { email: 'Ця пошта вже зайнята іншим користувачем.', name: 'The name field is required.' },
        }));
        renderForm({ user: editUser, can: { profile: true, roles: true } });

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        expect(screen.getByText('Ця пошта вже зайнята іншим користувачем.')).toBeTruthy();
        expect(screen.getByText('Заповніть це поле.')).toBeTruthy();
    });

    it('видалення — після підтвердження', () => {
        renderForm({ user: editUser, can: { profile: true, roles: true, delete: true } });

        fireEvent.click(screen.getByRole('button', { name: 'Видалити' }));

        const dialog = screen.getByRole('dialog', { name: 'Видалити користувача?' });
        expect(visits).toHaveLength(0);

        fireEvent.click(within(dialog).getByRole('button', { name: 'Видалити' }));

        expect(visits.at(-1)).toMatchObject({ method: 'delete', url: '/admin/users/5' });
    });
});
