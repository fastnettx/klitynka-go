// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Dashboard from '@/pages/Dashboard';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('@/components/StudentProgress/ProgressChart', () => ({ default: () => <div>графік</div> }));

const PARENT = { user: { id: 50, name: 'Ірина', email: 'iryna@example.com' }, roles: ['parent'], permissions: [] };

const course = (id, title) => ({
    id,
    title,
    subject: 'algebra',
    grade_level: 8,
    color: null,
    status: 'active',
    teacher: { id: 2, name: 'Наталія Петрівна', avatar_url: null },
});

const OLENA = {
    id: 7,
    name: 'Олена Коваль',
    linked_at: '2026-12-01T10:00:00Z',
    courses: [course(1, 'Алгебра 8'), course(2, 'Геометрія 8')],
};
const ANDRIY = { id: 8, name: 'Андрій Бойко', linked_at: '2026-12-02T10:00:00Z', courses: [course(1, 'Алгебра 8')] };
const NO_COURSES = { id: 9, name: 'Марко Бойко', linked_at: '2026-12-02T10:00:00Z', courses: [] };

function progressOf(name) {
    return {
        student: { id: 7, name },
        average: { score: 9, max_score: 10, percent: 90, grade_12: 11, count: 1 },
        on_time: { on_time: 1, handed_in: 1, missed: 1, percent: 50 },
        topics: [],
        timeline: [],
        assignments: [
            {
                assignment: {
                    id: 5,
                    title: 'Рівняння',
                    kind: 'homework',
                    status: 'published',
                    due_at: '2026-12-01T10:00:00Z',
                    topic: null,
                    max_points: 10,
                },
                cell: {
                    status: 'missing',
                    submission_id: null,
                    latest_submission_id: 35,
                    attempt: 1,
                    is_late: false,
                    score: null,
                    max_score: null,
                    percent: null,
                    grade_12: null,
                },
            },
        ],
    };
}

function renderHome(props = {}, roles = ['parent']) {
    setPage({ url: '/dashboard', props: { auth: { ...PARENT, roles } } });

    return render(
        <ToastProvider>
            <Dashboard {...props} />
        </ToastProvider>,
    );
}

describe('Кабінет батьків', () => {
    beforeEach(() => resetInertia());

    it('без дітей пропонує ввести код; порожній код не надсилає', () => {
        renderHome({ children: [], parent: { child: null, course: null, progress: null } });

        expect(screen.getByText('Кабінет батьків', { selector: 'p.eyebrow' })).toBeTruthy();
        expect(screen.getByText('Привʼяжіть акаунт дитини')).toBeTruthy();
        expect(screen.queryByRole('region', { name: 'Що зробити' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Привʼязати' }));

        expect(screen.getByText('Введіть код із профілю дитини.')).toBeTruthy();
        expect(visits).toHaveLength(0);
    });

    it('надсилає код великими літерами без пробілів по краях', () => {
        renderHome({ children: [] });

        fireEvent.change(screen.getByLabelText('Код дитини'), { target: { value: ' k7m2 qxpa ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Привʼязати' }));

        expect(visits[0]).toMatchObject({ method: 'post', url: '/children', data: { code: 'K7M2 QXPA' } });
    });

    it('показує відмову сервера біля поля', () => {
        respondWith(() => ({ errors: { code: 'This code has expired. Ask your child for a new one.' } }));
        renderHome({ children: [] });

        fireEvent.change(screen.getByLabelText('Код дитини'), { target: { value: 'OLDCODE1' } });
        fireEvent.click(screen.getByRole('button', { name: 'Привʼязати' }));

        expect(screen.getByText('Термін дії коду минув. Попросіть дитину створити новий у профілі.')).toBeTruthy();
    });

    it('одна дитина з одним курсом — імʼя, курс і прогрес з посиланням на роботу', () => {
        renderHome({ children: [ANDRIY], parent: { child: 8, course: 1, progress: progressOf('Андрій Бойко') } });

        expect(screen.getByRole('heading', { name: 'Андрій Бойко' })).toBeTruthy();
        expect(screen.getByText('Алгебра 8')).toBeTruthy();
        expect(screen.getByText(/Наталія Петрівна/)).toBeTruthy();
        expect(screen.queryByLabelText('Курс')).toBeNull();
        expect(screen.getByRole('link', { name: /Рівняння/ }).getAttribute('href')).toBe('/submissions/35');
    });

    it('двоє дітей — вкладки; обрані дитина й курс від сервера; вибір іде в адресу', () => {
        renderHome({ children: [OLENA, ANDRIY], parent: { child: 7, course: 2, progress: progressOf('Олена') } });

        const tabs = screen.getByRole('tablist', { name: 'Діти' });
        expect(within(tabs).getByRole('tab', { name: 'Олена Коваль' }).getAttribute('aria-selected')).toBe('true');
        expect(screen.getByLabelText('Курс').value).toBe('2');

        fireEvent.change(screen.getByLabelText('Курс'), { target: { value: '1' } });
        expect(visits[0]).toMatchObject({ method: 'get', url: '/dashboard', data: { child: 7, course: '1' } });

        fireEvent.click(within(tabs).getByRole('tab', { name: 'Андрій Бойко' }));
        expect(visits[1]).toMatchObject({ method: 'get', url: '/dashboard', data: { child: 8 } });
    });

    it('дитина без курсів — пояснення замість прогресу', () => {
        renderHome({ children: [NO_COURSES], parent: { child: 9, course: null, progress: null } });

        expect(screen.getByText('Дитина ще не в жодному курсі')).toBeTruthy();
    });

    it('«Додати дитину» відкриває форму коду', () => {
        renderHome({ children: [ANDRIY], parent: { child: 8, course: 1, progress: progressOf('Андрій') } });

        fireEvent.click(screen.getByRole('button', { name: 'Додати дитину' }));
        const card = screen.getByRole('region', { name: 'Привʼязати ще одну дитину' });
        expect(within(card).getByLabelText('Код дитини')).toBeTruthy();

        fireEvent.click(within(card).getByRole('button', { name: 'Скасувати' }));
        expect(screen.queryByRole('region', { name: 'Привʼязати ще одну дитину' })).toBeNull();
    });

    it('прибирає дитину з кабінету після підтвердження', async () => {
        renderHome({ children: [ANDRIY], parent: { child: 8, course: 1, progress: progressOf('Андрій') } });

        fireEvent.click(screen.getByRole('button', { name: 'Прибрати з кабінету' }));
        const dialog = await screen.findByRole('dialog', { name: 'Прибрати дитину з кабінету?' });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Прибрати' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[0]).toMatchObject({ method: 'delete', url: '/children/8' });
    });

    it('учень, який водночас батьки, бачить «Сьогодні», а не кабінет батьків', () => {
        renderHome({ children: [ANDRIY], todo: { active: [], done: [] } }, ['student', 'parent']);

        expect(screen.getByText('Сьогодні', { selector: 'p.eyebrow' })).toBeTruthy();
        expect(screen.queryByText('Кабінет батьків')).toBeNull();
    });
});
