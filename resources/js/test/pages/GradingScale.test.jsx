// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Courses/Show';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const STANDARD = [96, 90, 84, 76, 68, 60, 52, 44, 36, 26, 16, 0].map((min, index) => ({ grade: 12 - index, min }));

const course = (overrides = {}) => ({
    id: 7,
    title: 'Алгебра 8 клас',
    subject: 'algebra',
    grade_level: 8,
    description: null,
    color: null,
    status: 'active',
    teacher: { id: 1, name: 'Наталія Петрівна', avatar_url: null },
    my_role: 'teacher',
    ...overrides,
});

const CAN = {
    update: true,
    archive: true,
    delete: true,
    manageGradingScale: true,
    viewGradebook: true,
    manageAssignments: true,
};

function renderSettings(props = {}) {
    setPage({ url: '/courses/7?tab=settings' });
    const all = {
        can: CAN,
        course: course(),
        gradingScale: { thresholds: STANDARD, default_thresholds: STANDARD, is_custom: false },
        tab: 'settings',
        tabs: ['overview', 'settings'],
        topics: [],
        ...props,
    };
    const view = (next) => (
        <ToastProvider>
            <Show {...all} {...next} />
        </ToastProvider>
    );
    const utils = render(view({}));

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

const minField = (grade) => screen.getByLabelText(`Оцінка ${grade}: від скількох відсотків`);

describe('Шкала оцінок курсу', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
    });

    it('зберігає нові пороги лише після підтвердження перерахунку', async () => {
        const { rerenderWith } = renderSettings();

        const save = screen.getByRole('button', { name: 'Зберегти шкалу' });
        expect(save.disabled).toBe(true);
        expect(minField(1).disabled).toBe(true);
        expect(screen.getByText(/Зараз діє стандартна шкала/)).toBeTruthy();

        fireEvent.change(minField(9), { target: { value: '78' } });
        expect(screen.getByText('78–83%')).toBeTruthy();
        fireEvent.click(save);

        const dialog = screen.getByRole('dialog');
        expect(within(dialog).getByText(/Оцінки всіх уже перевірених робіт курсу буде перераховано/)).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Зберегти й перерахувати' }));

        await waitFor(() => expect(visits).toHaveLength(1));
        expect(visits[0]).toMatchObject({ method: 'put', url: '/courses/7/grading-scale' });
        expect(visits[0].data.thresholds).toHaveLength(12);
        expect(visits[0].data.thresholds[3]).toEqual({ grade: 9, min: 78 });
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

        // Сервер повертає сторінку з новою шкалою.
        const saved = STANDARD.map((row) => (row.grade === 9 ? { ...row, min: 78 } : row));
        rerenderWith({ gradingScale: { thresholds: saved, default_thresholds: STANDARD, is_custom: true } });
        expect(screen.getByText(/Пороги курсу відрізняються від стандартної шкали/)).toBeTruthy();
        expect(minField(9).value).toBe('78');
        expect(screen.getByRole('button', { name: 'Зберегти шкалу' }).disabled).toBe(true);
    });

    it('не дає зберегти пороги, що не зростають, і скидає до стандартних', () => {
        const custom = STANDARD.map((row) => (row.grade === 12 ? { ...row, min: 98 } : row));
        renderSettings({ gradingScale: { thresholds: custom, default_thresholds: STANDARD, is_custom: true } });

        fireEvent.change(minField(11), { target: { value: '99' } });
        expect(screen.getByRole('alert').textContent).toBe('Поріг оцінки 12 має бути вищим, ніж для 11.');
        expect(screen.getByRole('button', { name: 'Зберегти шкалу' }).disabled).toBe(true);

        fireEvent.change(minField(11), { target: { value: 'abc' } });
        expect(screen.getByRole('alert').textContent).toBe('Поріг для оцінки 11 — ціле число від 0 до 100.');

        fireEvent.click(screen.getByRole('button', { name: 'Стандартна шкала' }));
        expect(minField(12).value).toBe('96');
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('помилку сервера показує діалог і лишається відкритим', async () => {
        respondWith(() => ({
            errors: { thresholds: 'The course is archived. Its grading scale can no longer be changed.' },
        }));
        renderSettings();

        fireEvent.change(minField(9), { target: { value: '78' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти шкалу' }));
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти й перерахувати' }));

        expect(
            await within(screen.getByRole('dialog')).findByText('Курс в архіві — шкалу оцінок змінити вже не можна.'),
        ).toBeTruthy();
    });

    it('в архівному курсі шкала лише для перегляду', () => {
        renderSettings({ course: course({ status: 'archived' }) });

        expect(screen.getByText('Курс в архіві — шкалу змінити не можна.')).toBeTruthy();
        expect(minField(12).disabled).toBe(true);
    });

    it('асистент без права на шкалу її не бачить', () => {
        renderSettings({ can: { ...CAN, manageGradingScale: false }, gradingScale: null });

        expect(screen.queryByRole('heading', { name: 'Шкала оцінок' })).toBeNull();
    });

    it('шапка курсу веде в журнал і на перевірку', () => {
        renderSettings();

        expect(screen.getByRole('link', { name: 'Журнал' }).getAttribute('href')).toBe('/courses/7/gradebook');
        expect(screen.getByRole('link', { name: 'Перевірка робіт' }).getAttribute('href')).toBe('/courses/7/review');
    });

    it('учень курсу не бачить ні журналу, ні перевірки', () => {
        renderSettings({
            can: {},
            course: course({ my_role: 'student' }),
            gradingScale: null,
            tab: 'overview',
            tabs: ['overview'],
        });

        expect(screen.queryByRole('link', { name: 'Журнал' })).toBeNull();
        expect(screen.queryByRole('link', { name: 'Перевірка робіт' })).toBeNull();
    });
});
