// @vitest-environment jsdom
import { fireEvent, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Index from '@/pages/Admin/LessonRequests/Index';
import { paginate, renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const request = (id, status, overrides = {}) => ({
    id,
    name: `Мама ${id}`,
    contact: '+380501112233',
    subject: { value: 'geometry', label: 'Геометрія' },
    grade_level: 8,
    comment: 'Хочемо підтягнути геометрію перед контрольною, бо останні оцінки не дуже.',
    status,
    status_label: { new: 'Нова', contacted: 'Звʼязалися', closed: 'Закрита' }[status],
    status_color: { new: 'warning', contacted: 'info', closed: 'gray' }[status],
    created_at: '2026-12-05T10:00:00Z',
    ...overrides,
});

function renderIndex(can = { update: true }) {
    setAdminPage('/admin/lesson-requests', can);

    return renderPage(Index, {
        can,
        filters: { search: null, status: null },
        items: paginate([
            request(1, 'new'),
            request(2, 'contacted', { subject: null, comment: null }),
            request(3, 'closed'),
        ]),
        sort: { column: 'created_at', direction: 'desc' },
    });
}

const rows = () => screen.getAllByRole('row').slice(1);

describe('Адмінка: заявки на заняття', () => {
    beforeEach(() => resetInertia());

    it('дії статусу видно лише там, де вони доречні', () => {
        renderIndex();

        const [fresh, contacted, closed] = rows();
        expect(within(fresh).getByRole('button', { name: 'Звʼязалися' })).toBeTruthy();
        expect(within(fresh).getByRole('button', { name: 'Закрити' })).toBeTruthy();
        expect(within(contacted).queryByRole('button', { name: 'Звʼязалися' })).toBeNull();
        expect(within(contacted).getByRole('button', { name: 'Закрити' })).toBeTruthy();
        expect(within(closed).queryByRole('button', { name: 'Закрити' })).toBeNull();
        expect(within(closed).getByRole('button', { name: 'Видалити' })).toBeTruthy();
    });

    it('показує контакт, порожні поля прочерком і скорочує коментар', () => {
        renderIndex();

        const [fresh, contacted] = rows();
        expect(within(fresh).getByText('+380501112233')).toBeTruthy();
        expect(within(fresh).getByTitle(/Хочемо підтягнути/).textContent).toMatch(/…$/);
        expect(within(contacted).getAllByText('—')).toHaveLength(2);
        expect(screen.getByRole('combobox', { name: 'Статус' })).toBeTruthy();
    });

    it('«Звʼязалися» міняє статус', () => {
        renderIndex();

        fireEvent.click(within(rows()[0]).getByRole('button', { name: 'Звʼязалися' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'put',
            url: '/admin/lesson-requests/1/status',
            data: { status: 'contacted' },
        });
    });

    it('видалення — після підтвердження', () => {
        renderIndex();

        fireEvent.click(within(rows()[2]).getByRole('button', { name: 'Видалити' }));

        const dialog = screen.getByRole('dialog', { name: 'Видалити заявку?' });
        expect(within(dialog).getByText('Імʼя й контакт людини буде видалено назавжди.')).toBeTruthy();
        expect(visits).toHaveLength(0);

        fireEvent.click(within(dialog).getByRole('button', { name: 'Видалити' }));
        expect(visits.at(-1)).toMatchObject({ method: 'delete', url: '/admin/lesson-requests/3' });
    });

    it('без права — лише перегляд', () => {
        renderIndex({ update: false });

        expect(screen.queryByRole('button', { name: 'Звʼязалися' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Видалити' })).toBeNull();
    });
});
