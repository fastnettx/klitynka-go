// @vitest-environment jsdom
import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Index from '@/pages/Admin/TeacherApplications/Index';
import Show from '@/pages/Admin/TeacherApplications/Show';
import { paginate, renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, respondWith, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const STATUSES = [
    { value: 'pending', label: 'На розгляді' },
    { value: 'approved', label: 'Підтверджено' },
    { value: 'rejected', label: 'Відхилено' },
    { value: 'cancelled', label: 'Скасовано' },
];

const application = {
    id: 3,
    user: { name: 'Ірина', email: 'iryna@example.com' },
    subjects: [{ value: 'algebra', label: 'Алгебра' }],
    status: 'pending',
    status_label: 'На розгляді',
    registered_via: 'Пошта + Google',
    created_at: '2026-12-05T10:00:00Z',
    can_review: true,
    experience: 'Пʼять років у школі.',
    contact: '@iryna',
    reviewer: null,
    reviewed_at: null,
    reject_reason: null,
};

describe('Адмінка: заявки викладачів — список', () => {
    beforeEach(() => {
        resetInertia();
        setAdminPage('/admin/teacher-applications', { review: true });
    });

    it('показує заявника, предмети, статус і дії розгляду', () => {
        renderPage(Index, {
            filters: { search: null, status: 'pending' },
            items: paginate([application, { ...application, id: 4, status: 'approved', can_review: false }]),
            sort: { column: 'created_at', direction: 'desc' },
            statuses: STATUSES,
        });

        expect(screen.getByRole('combobox', { name: 'Статус' }).value).toBe('pending');

        const rows = screen.getAllByRole('row').slice(1);
        expect(within(rows[0]).getByText('iryna@example.com')).toBeTruthy();
        expect(within(rows[0]).getByText('Пошта + Google')).toBeTruthy();
        expect(within(rows[0]).getByRole('button', { name: 'Підтвердити' })).toBeTruthy();
        expect(within(rows[0]).getByRole('link', { name: 'Переглянути' }).getAttribute('href')).toBe(
            '/admin/teacher-applications/3',
        );
        expect(within(rows[1]).queryByRole('button', { name: 'Підтвердити' })).toBeNull();
        expect(within(rows[1]).queryByRole('button', { name: 'Відхилити' })).toBeNull();
    });

    it('«Усі» статуси — status=all', () => {
        renderPage(Index, { filters: { status: 'pending' }, items: paginate([]), statuses: STATUSES });

        fireEvent.change(screen.getByRole('combobox', { name: 'Статус' }), { target: { value: 'all' } });

        expect(visits.at(-1)).toMatchObject({
            method: 'get',
            url: '/admin/teacher-applications',
            data: { status: 'all' },
        });
    });
});

describe('Адмінка: картка заявки викладача', () => {
    beforeEach(() => {
        resetInertia();
        setAdminPage('/admin/teacher-applications/3', { review: true });
    });

    it('показує анкету й рішення', () => {
        renderPage(Show, {
            application: {
                ...application,
                status: 'rejected',
                status_label: 'Відхилено',
                can_review: false,
                reviewer: { name: 'Марія Рецензентка' },
                reject_reason: 'Мало досвіду.',
            },
        });

        expect(screen.getByText('Пʼять років у школі.')).toBeTruthy();
        expect(screen.getByText('Мало досвіду.')).toBeTruthy();
        expect(screen.getByText('Марія Рецензентка')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Підтвердити' })).toBeNull();
    });

    it('підтвердження — після запитання', async () => {
        renderPage(Show, { application });

        fireEvent.click(screen.getByRole('button', { name: 'Підтвердити' }));

        const dialog = screen.getByRole('dialog', { name: 'Підтвердити заявку?' });
        expect(within(dialog).getByText('Людина отримає роль викладача й лист про це.')).toBeTruthy();

        fireEvent.click(within(dialog).getByRole('button', { name: 'Підтвердити' }));

        expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/admin/teacher-applications/3/approval' });
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    });

    it('відмова вимагає причину й надсилає її без пробілів по краях', () => {
        renderPage(Show, { application });

        fireEvent.click(screen.getByRole('button', { name: 'Відхилити' }));

        const dialog = screen.getByRole('dialog', { name: 'Відхилити заявку' });
        expect(within(dialog).getByText(/Нову заявку можна буде подати через 7 днів/)).toBeTruthy();

        fireEvent.click(within(dialog).getByRole('button', { name: 'Відхилити' }));
        expect(within(dialog).getByText('Заповніть це поле.')).toBeTruthy();
        expect(visits).toHaveLength(0);

        fireEvent.change(within(dialog).getByLabelText('Причина'), { target: { value: '  Мало досвіду.  ' } });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Відхилити' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'post',
            url: '/admin/teacher-applications/3/rejection',
            data: { reason: 'Мало досвіду.' },
        });
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('помилку причини від сервера показує під полем', () => {
        respondWith(() => ({ errors: { reason: 'The reason field must not be greater than 1000 characters.' } }));
        renderPage(Show, { application });

        fireEvent.click(screen.getByRole('button', { name: 'Відхилити' }));
        const dialog = screen.getByRole('dialog', { name: 'Відхилити заявку' });
        fireEvent.change(within(dialog).getByLabelText('Причина'), { target: { value: 'Причина' } });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Відхилити' }));

        expect(within(dialog).getByText('Не більше 1000 символів.')).toBeTruthy();
    });

    it('«Заявку вже розглянуто» приходить тостом', async () => {
        respondWith(() => ({ flash: { error: 'Заявку вже розглянуто' } }));
        const { rerender } = renderPage(Show, { application });

        fireEvent.click(screen.getByRole('button', { name: 'Підтвердити' }));
        fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Підтвердити' }));
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

        // Справжня Inertia після відповіді перемальовує всю сторінку з новим флешем.
        rerender(
            <ToastProvider>
                <Show application={{ ...application, can_review: false }} />
            </ToastProvider>,
        );

        expect(await screen.findByText('Заявку вже розглянуто')).toBeTruthy();
    });
});
