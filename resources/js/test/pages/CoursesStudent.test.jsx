// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Student from '@/pages/Courses/Student';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const student = (overrides = {}) => ({
    id: 50,
    user: { id: 21, name: 'Іван Коваль', email: 'ivan@example.com', avatar_url: null },
    group: { id: 3, name: '8-А', color: 'blue' },
    joined_at: '2026-09-01T10:00:00Z',
    ...overrides,
});

const groups = [
    { id: 3, name: '8-А', color: 'blue' },
    { id: 4, name: '8-Б', color: 'green' },
];

const notes = [
    {
        id: 2,
        body: 'Плутає знаки при перенесенні.',
        author: { id: 1, name: 'Наталія Петрівна', avatar_url: null },
        created_at: '2026-12-10T10:00:00Z',
        mine: true,
    },
    {
        id: 1,
        body: 'Добре розвʼязує текстові задачі.',
        author: { id: 9, name: 'Ольга Миколаївна', avatar_url: null },
        created_at: '2026-11-02T10:00:00Z',
        mine: false,
    },
];

function renderStudent(props = {}) {
    return render(
        <ToastProvider>
            <Student course={{ id: 7, title: 'Алгебра 8 клас' }} student={student()} {...props} />
        </ToastProvider>,
    );
}

describe('Картка учня', () => {
    beforeEach(() => {
        resetInertia();
        setPage({
            url: '/courses/7/students/21',
            props: { auth: { user: { name: 'Наталія', email: 'teacher@example.com' }, roles: [], permissions: [] } },
        });
    });

    it('викладач переводить учня в іншу групу й робить індивідуальним', () => {
        renderStudent({ can: { manageStudents: true, manageNotes: true }, groups, notes: [] });

        expect(screen.getByRole('heading', { level: 1, name: 'Іван Коваль' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'До курсу «Алгебра 8 клас»' }).getAttribute('href')).toBe('/courses/7');

        const move = screen.getByRole('button', { name: 'Перевести' });

        expect(move.disabled).toBe(true);

        fireEvent.change(screen.getByLabelText('Де навчається учень'), { target: { value: '4' } });
        fireEvent.click(move);
        expect(visits[0]).toEqual({ method: 'put', url: '/courses/7/students/21/group', data: { study_group_id: 4 } });

        fireEvent.change(screen.getByLabelText('Де навчається учень'), { target: { value: '' } });
        fireEvent.click(move);
        expect(visits[1]).toEqual({
            method: 'put',
            url: '/courses/7/students/21/group',
            data: { study_group_id: null },
        });
    });

    it('адміністратор переводить учня, але нотаток викладача не бачить', () => {
        renderStudent({ can: { manageStudents: true, manageNotes: false }, groups });

        expect(screen.getByLabelText('Де навчається учень')).toBeTruthy();
        expect(screen.queryByRole('heading', { name: 'Нотатки' })).toBeNull();
        expect(screen.queryByLabelText('Нова нотатка')).toBeNull();
    });

    it('нотатки — як прислав сервер (нові зверху); видалити можна лише свою', async () => {
        renderStudent({ can: { manageStudents: true, manageNotes: true }, groups, notes });

        const items = within(document.querySelector('.note-list')).getAllByRole('listitem');

        expect(items.map((item) => item.querySelector('.note-body').textContent)).toEqual([
            'Плутає знаки при перенесенні.',
            'Добре розвʼязує текстові задачі.',
        ]);
        expect(within(items[1]).getByText(/Ольга Миколаївна/)).toBeTruthy();
        expect(within(items[0]).queryByText(/Наталія Петрівна/)).toBeNull();
        expect(within(items[1]).queryByRole('button')).toBeNull();

        const trash = within(items[0]).getByRole('button', { name: /^Видалити нотатку від/ });

        trash.focus();
        fireEvent.click(trash);
        fireEvent.click(screen.getByRole('button', { name: 'Видалити нотатку' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[0]).toMatchObject({ method: 'delete', url: '/student-notes/2' });
        await waitFor(() => expect(document.activeElement).toBe(trash));
    });

    it('нова нотатка надсилається без зайвих пробілів', () => {
        renderStudent({ can: { manageStudents: true, manageNotes: true }, groups, notes: [] });

        expect(screen.getByText('Нотаток поки немає.')).toBeTruthy();
        fireEvent.change(screen.getByLabelText('Нова нотатка'), { target: { value: '  Пропустив урок.  ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Додати нотатку' }));

        expect(visits[0]).toEqual({
            method: 'post',
            url: '/courses/7/students/21/notes',
            data: { body: 'Пропустив урок.' },
        });
        expect(screen.getByLabelText('Нова нотатка').value).toBe('');
    });

    it('вилучення — через підтвердження, сервер повертає до курсу', async () => {
        renderStudent({ can: { manageStudents: true, manageNotes: true }, groups, notes: [] });

        fireEvent.click(screen.getByRole('button', { name: 'Вилучити з курсу' }));
        const dialog = screen.getByRole('dialog', { name: 'Вилучити Іван Коваль з курсу?' });

        expect(within(dialog).getByText('Разом з учнем зникнуть і ваші нотатки про нього.')).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Вилучити з курсу' }));

        await waitFor(() => expect(visits[0]).toMatchObject({ method: 'delete', url: '/courses/7/members/21' }));
    });

    it('асистент бачить картку учня без нотаток і керування', () => {
        renderStudent({ can: { manageStudents: false, manageNotes: false } });

        expect(screen.getByText('ivan@example.com')).toBeTruthy();
        expect(screen.getByText('8-А')).toBeTruthy();
        expect(screen.queryByRole('heading', { name: 'Група' })).toBeNull();
        expect(screen.queryByRole('heading', { name: 'Нотатки' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Вилучити з курсу' })).toBeNull();
    });
});
