// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Index from '@/pages/Courses/Index';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const page = (data, overrides = {}) => ({
    data,
    current_page: 1,
    last_page: 1,
    per_page: 15,
    total: data.length,
    ...overrides,
});

const teacherCourse = {
    id: 7,
    title: 'Алгебра 8 клас',
    subject: 'algebra',
    grade_level: 8,
    description: null,
    color: null,
    status: 'active',
    teacher: { id: 1, name: 'Наталія Петрівна', avatar_url: null },
    my_role: 'teacher',
    students_count: 12,
    groups_count: 2,
    topics_count: 3,
};

const studentCourse = {
    id: 8,
    title: 'Геометрія 9 клас',
    subject: 'geometry',
    grade_level: 9,
    description: null,
    color: null,
    status: 'active',
    teacher: { id: 1, name: 'Наталія Петрівна', avatar_url: null },
    my_role: 'student',
    my_group: { id: 3, name: '9-Б', color: 'green' },
    topics_count: 2,
};

function renderIndex(props) {
    return render(
        <ToastProvider>
            <Index {...props} />
        </ToastProvider>,
    );
}

describe('Курси', () => {
    beforeEach(() => {
        resetInertia();
        setPage({
            url: '/courses',
            props: { auth: { user: { name: 'Наталія', email: 'teacher@example.com' }, roles: [], permissions: [] } },
        });
    });

    it('викладач бачить плитки й створює курс із предметом і класом', () => {
        renderIndex({ canCreate: true, canJoin: false, courses: page([teacherCourse]) });

        expect(screen.getByRole('heading', { level: 1, name: 'Курси' })).toBeTruthy();
        const tile = screen.getByRole('link', { name: /Алгебра 8 клас/ });

        expect(tile.getAttribute('href')).toBe('/courses/7');
        expect(within(tile).getByText('12 учнів')).toBeTruthy();
        expect(within(tile).getByText('3 теми')).toBeTruthy();
        expect(screen.queryByRole('link', { name: /Приєднатися до курсу/ })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Новий курс' }));
        const dialog = screen.getByRole('dialog', { name: 'Новий курс' });

        fireEvent.change(within(dialog).getByLabelText('Назва курсу'), { target: { value: '  Геометрія 7  ' } });
        fireEvent.change(within(dialog).getByLabelText('Предмет'), { target: { value: 'geometry' } });
        fireEvent.change(within(dialog).getByLabelText('Клас'), { target: { value: '7' } });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Створити курс' }));

        expect(visits[0]).toEqual({
            method: 'post',
            url: '/courses',
            data: { title: 'Геометрія 7', subject: 'geometry', grade_level: 7, description: null, color: null },
        });
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('помилка сервера під полем назви — українською', () => {
        renderIndex({ canCreate: true, courses: page([teacherCourse]) });
        fireEvent.click(screen.getByRole('button', { name: 'Новий курс' }));

        respondWith(() => ({ errors: { title: 'The title field is required.' } }));
        fireEvent.click(screen.getByRole('button', { name: 'Створити курс' }));

        expect(screen.getByText('Заповніть це поле.')).toBeTruthy();
        expect(screen.getByRole('dialog', { name: 'Новий курс' })).toBeTruthy();
    });

    it('учень бачить «Мої курси» з викладачем і без кнопки створення', () => {
        renderIndex({ canCreate: false, canJoin: true, courses: page([studentCourse]) });

        expect(screen.getByRole('heading', { level: 1, name: 'Мої курси' })).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Новий курс' })).toBeNull();

        const tile = screen.getByRole('link', { name: /Геометрія 9 клас/ });

        expect(within(tile).getByText('Викладач: Наталія Петрівна')).toBeTruthy();
        expect(within(tile).queryByText(/учн/)).toBeNull();
    });

    it('учень бачить свою групу на плитці й кнопку вступу за кодом', () => {
        renderIndex({ canCreate: false, canJoin: true, courses: page([studentCourse]) });

        expect(within(screen.getByRole('link', { name: /Геометрія 9 клас/ })).getByText('9-Б')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Приєднатися до курсу' }).getAttribute('href')).toBe('/join');
    });

    it('порожній список підказує, що робити далі', () => {
        const { unmount } = renderIndex({ canCreate: true, canJoin: false, courses: page([]) });

        expect(screen.getByRole('heading', { name: 'Почніть з першого курсу' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Створити курс' })).toBeTruthy();
        unmount();

        renderIndex({ canCreate: false, canJoin: true, courses: page([]) });

        expect(screen.getByRole('heading', { name: 'Курсів поки немає' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Ввести код курсу' }).getAttribute('href')).toBe('/join');
    });

    it('сторінки списку — посиланнями з номером сторінки', () => {
        renderIndex({ canCreate: true, courses: page([teacherCourse], { current_page: 2, last_page: 3, total: 40 }) });

        const pager = screen.getByRole('navigation', { name: 'Сторінки' });

        expect(within(pager).getByText('Сторінка 2 з 3 · всього 40')).toBeTruthy();
        expect(within(pager).getByRole('link', { name: 'Назад' }).getAttribute('href')).toBe('/courses?page=1');
        expect(within(pager).getByRole('link', { name: 'Далі' }).getAttribute('href')).toBe('/courses?page=3');
    });
});
