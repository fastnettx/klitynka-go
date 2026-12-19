// @vitest-environment jsdom
import { fireEvent, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import Form from '@/pages/Admin/Courses/Form';
import Index from '@/pages/Admin/Courses/Index';
import { paginate, renderPage, setAdminPage } from '@/test/adminPage';
import { resetInertia, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const SUBJECTS = [
    { value: 'math', label: 'Математика' },
    { value: 'algebra', label: 'Алгебра' },
    { value: 'geometry', label: 'Геометрія' },
];
const TEACHERS = [
    { value: 1, label: 'Наталія Петрівна' },
    { value: 2, label: 'Олег Іванович' },
];

const course = (id, status) => ({
    id,
    title: `Курс ${id}`,
    subject: 'algebra',
    grade_level: 8,
    teacher: { id: 1, name: 'Наталія Петрівна' },
    status,
    students_count: 12,
    topics_count: 3,
    created_at: '2026-12-05T10:00:00Z',
    can_delete: status === 'archived',
});

describe('Адмінка: курси — список', () => {
    beforeEach(() => resetInertia());

    function renderIndex(can) {
        setAdminPage('/admin/courses', can);
        renderPage(Index, {
            can,
            filters: { search: null },
            items: paginate([course(1, 'active'), course(2, 'archived')]),
            sort: { column: 'created_at', direction: 'desc' },
            subjects: SUBJECTS,
        });
    }

    it('видалити можна лише курс в архіві', () => {
        renderIndex({ create: true, edit: true, delete: true });

        const [active, archived] = screen.getAllByRole('row').slice(1);
        expect(within(active).getByText('Алгебра')).toBeTruthy();
        expect(within(active).getByText('Активний')).toBeTruthy();
        expect(within(active).queryByRole('button', { name: 'Видалити' })).toBeNull();
        expect(within(archived).getByText('В архіві')).toBeTruthy();

        fireEvent.click(within(archived).getByRole('button', { name: 'Видалити' }));
        const dialog = screen.getByRole('dialog', { name: 'Видалити курс?' });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Видалити' }));

        expect(visits.at(-1)).toMatchObject({ method: 'delete', url: '/admin/courses/2' });
    });

    it('без прав — без кнопок', () => {
        renderIndex({ create: false, edit: false, delete: false });

        expect(screen.queryByRole('link', { name: 'Створити курс' })).toBeNull();
        expect(screen.queryByRole('link', { name: 'Змінити' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Видалити' })).toBeNull();
    });
});

describe('Адмінка: курси — форма', () => {
    beforeEach(() => resetInertia());

    it('створює курс із числами замість рядків', () => {
        setAdminPage('/admin/courses/create', {});
        renderPage(Form, { course: null, subjects: SUBJECTS, teachers: TEACHERS });

        fireEvent.change(screen.getByLabelText('Назва'), { target: { value: ' Геометрія 9 ' } });
        fireEvent.change(screen.getByLabelText('Предмет'), { target: { value: 'geometry' } });
        fireEvent.change(screen.getByLabelText('Клас'), { target: { value: '9' } });
        fireEvent.change(screen.getByLabelText('Викладач'), { target: { value: '2' } });
        expect(screen.getByText('Попередній викладач лишається в курсі асистентом.')).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Створити' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'post',
            url: '/admin/courses',
            data: {
                title: 'Геометрія 9',
                subject: 'geometry',
                grade_level: 9,
                teacher_id: 2,
                status: 'active',
                description: null,
            },
        });
    });

    it('редагує курс; «Видалити» — лише для курсу в архіві', () => {
        setAdminPage('/admin/courses/1/edit', { delete: true });
        const { unmount } = renderPage(Form, {
            can: { delete: true },
            course: { ...course(1, 'active'), teacher_id: 1, description: 'Опис' },
            subjects: SUBJECTS,
            teachers: TEACHERS,
        });

        expect(screen.queryByRole('button', { name: 'Видалити' })).toBeNull();
        fireEvent.change(screen.getByLabelText('Стан'), { target: { value: 'archived' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));
        expect(visits.at(-1)).toMatchObject({
            method: 'put',
            url: '/admin/courses/1',
            data: { status: 'archived', teacher_id: 1, grade_level: 8 },
        });
        unmount();

        renderPage(Form, {
            can: { delete: true },
            course: { ...course(2, 'archived'), teacher_id: 1 },
            subjects: SUBJECTS,
            teachers: TEACHERS,
        });
        expect(screen.getByRole('button', { name: 'Видалити' })).toBeTruthy();
    });
});
