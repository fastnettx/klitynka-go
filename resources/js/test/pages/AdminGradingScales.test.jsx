// @vitest-environment jsdom
import { fireEvent, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Edit from '@/pages/Admin/GradingScales/Edit';
import Index from '@/pages/Admin/GradingScales/Index';
import { renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, respondWith, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const MINS = { 12: 95, 11: 90, 10: 85, 9: 75, 8: 65, 7: 55, 6: 45, 5: 35, 4: 25, 3: 15, 2: 5, 1: 0 };
const THRESHOLDS = Object.entries(MINS)
    .map(([grade, min]) => ({ grade: Number(grade), min }))
    .sort((a, b) => b.grade - a.grade);

describe('Адмінка: шкали оцінок — список', () => {
    beforeEach(() => {
        resetInertia();
        setAdminPage('/admin/grading-scales', {});
    });

    it('системну можна змінити, шкалу курсу — лише переглянути', () => {
        renderPage(Index, {
            filters: { search: null, kind: null },
            items: [
                {
                    id: 1,
                    name: 'Системна шкала',
                    kind: 'system',
                    course: null,
                    owner: null,
                    summary: '12 — від 95%, 11 — від 90%',
                    updated_at: '2026-12-05T10:00:00Z',
                    can_edit: true,
                },
                {
                    id: 2,
                    name: 'Шкала курсу',
                    kind: 'course',
                    course: 'Алгебра 8',
                    owner: 'Наталія Петрівна',
                    summary: '12 — від 96%',
                    updated_at: '2026-12-05T10:00:00Z',
                    can_edit: false,
                },
            ],
        });

        const [system, courseScale] = screen.getAllByRole('row').slice(1);
        expect(within(system).getByText('Системна')).toBeTruthy();
        expect(within(system).getByText('Нові курси')).toBeTruthy();
        expect(within(system).getByRole('link', { name: 'Змінити пороги' }).getAttribute('href')).toBe(
            '/admin/grading-scales/1/edit',
        );
        expect(within(courseScale).getByText('Курсу')).toBeTruthy();
        expect(within(courseScale).queryByRole('link', { name: 'Змінити пороги' })).toBeNull();
        expect(screen.queryByRole('navigation', { name: 'Сторінки' })).toBeNull();

        const kind = screen.getByRole('combobox', { name: 'Тип' });
        expect([...kind.options].map((option) => option.textContent)).toEqual(['Усі', 'Системна', 'Шкали курсів']);
    });
});

describe('Адмінка: пороги системної шкали', () => {
    beforeEach(() => {
        resetInertia();
        setAdminPage('/admin/grading-scales/1/edit', {});
    });

    it('поля 12…2 заповнені, оцінка 1 — завжди 0 і не змінюється', () => {
        renderPage(Edit, { scale: { id: 1, thresholds: THRESHOLDS } });

        expect(screen.getByLabelText('Оцінка 12').value).toBe('95');
        expect(screen.getByLabelText('Оцінка 2').value).toBe('5');
        expect(screen.getByLabelText('Оцінка 1').disabled).toBe(true);
        expect(screen.getByLabelText('Оцінка 1').value).toBe('0');
        expect(screen.getByText('Оцінка 1 завжди від 0%: кожен відсоток має мати оцінку.')).toBeTruthy();
    });

    it('надсилає пороги числами, без min_1', () => {
        renderPage(Edit, { scale: { id: 1, thresholds: THRESHOLDS } });

        fireEvent.change(screen.getByLabelText('Оцінка 12'), { target: { value: '96' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        const { data, method, url } = visits.at(-1);
        expect([method, url]).toEqual(['put', '/admin/grading-scales/1']);
        expect(data.min_12).toBe(96);
        expect(data.min_2).toBe(5);
        expect(Object.keys(data)).toHaveLength(11);
        expect(data).not.toHaveProperty('min_1');
    });

    it('помилку показує біля свого поля', () => {
        respondWith(() => ({
            errors: {
                min_9: 'Має бути більше, ніж поріг оцінки 8 (65%).',
                min_12: 'The min 12 field must not be greater than 100.',
            },
        }));
        renderPage(Edit, { scale: { id: 1, thresholds: THRESHOLDS } });

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        const nine = screen.getByLabelText('Оцінка 9');
        expect(nine.getAttribute('aria-invalid')).toBe('true');
        expect(document.getElementById(`${nine.id}-error`).textContent).toBe(
            'Має бути більше, ніж поріг оцінки 8 (65%).',
        );
        expect(screen.getByText('Не більше 100.')).toBeTruthy();
        expect(screen.getByLabelText('Оцінка 10').getAttribute('aria-invalid')).toBeNull();
    });
});
