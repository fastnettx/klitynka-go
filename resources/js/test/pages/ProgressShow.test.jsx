// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Student from '@/pages/Courses/Student';
import Show from '@/pages/Progress/Show';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('@/components/StudentProgress/ProgressChart', () => ({ default: () => <div>графік</div> }));

const STUDENT = { user: { id: 7, name: 'Андрій', email: 'a@example.com' }, roles: ['student'], permissions: [] };

const PROGRESS = {
    student: { id: 7, name: 'Андрій Бойко' },
    average: { score: 18, max_score: 30, percent: 60, grade_12: 7, count: 3 },
    on_time: { on_time: 2, handed_in: 3, missed: 1, percent: 50 },
    topics: [
        {
            topic: { id: 1, title: 'Дроби' },
            summary: { score: 10, max_score: 10, percent: 100, grade_12: 12, count: 1 },
            level: 'strong',
        },
        {
            topic: { id: 2, title: 'Рівняння' },
            summary: { score: 1, max_score: 10, percent: 10, grade_12: 1, count: 1 },
            level: 'weak',
        },
        { topic: null, summary: { score: 7, max_score: 10, percent: 70, grade_12: 8, count: 1 }, level: null },
    ],
    timeline: [
        { assignment_id: 3, title: 'Дроби 1', graded_at: '2026-12-05T10:00:00Z', percent: 100, grade_12: 12 },
        { assignment_id: 4, title: 'Рівняння 1', graded_at: '2026-12-06T10:00:00Z', percent: 10, grade_12: 1 },
    ],
    assignments: [
        {
            assignment: {
                id: 3,
                title: 'Дроби 1',
                kind: 'homework',
                status: 'published',
                due_at: null,
                topic: { id: 1, title: 'Дроби' },
                max_points: 10,
            },
            cell: {
                status: 'graded',
                submission_id: 31,
                latest_submission_id: 31,
                attempt: 1,
                is_late: false,
                score: 10,
                max_score: 10,
                percent: 100,
                grade_12: 12,
            },
        },
        {
            assignment: {
                id: 5,
                title: 'Рівняння 2',
                kind: 'homework',
                status: 'published',
                due_at: '2026-12-01T10:00:00Z',
                topic: { id: 2, title: 'Рівняння' },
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

function renderProgress(props = {}) {
    setPage({ url: '/progress', props: { auth: STUDENT } });

    return render(
        <ToastProvider>
            <Show courses={[{ id: 1, title: 'Алгебра 8' }]} progress={PROGRESS} selected={1} {...props} />
        </ToastProvider>,
    );
}

describe('Прогрес учня', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
    });

    it('показує середню, вчасність, теми й завдання учня', () => {
        renderProgress();

        expect(screen.getByRole('img', { name: /оцінка 7, достатній рівень/ })).toBeTruthy();
        expect(screen.getByText('50%')).toBeTruthy();
        expect(screen.getByText('вчасно 2 з 4 · 1 пропущене')).toBeTruthy();
        expect(screen.getByText('сильна тема')).toBeTruthy();
        expect(screen.getByText('варто підтягнути')).toBeTruthy();
        expect(screen.getByText('Без теми')).toBeTruthy();
        expect(screen.getByRole('img', { name: 'Графік оцінок за порядком перевірки: 12, 1.' })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Дроби 1' }).getAttribute('href')).toBe('/submissions/31');
        expect(screen.getByText('Пропущено')).toBeTruthy();
        // Пропущене теж відкривається — на поточну спробу учня.
        expect(screen.getByRole('link', { name: 'Рівняння 2' }).getAttribute('href')).toBe('/submissions/35');
        // Курс один — вибирати нічого.
        expect(screen.queryByLabelText('Курс')).toBeNull();
    });

    it('перемикає курс через адресу, якщо їх кілька', () => {
        renderProgress({
            courses: [
                { id: 1, title: 'Алгебра 8' },
                { id: 2, title: 'Геометрія 8' },
            ],
        });

        const select = screen.getByLabelText('Курс');
        expect(
            within(select)
                .getAllByRole('option')
                .map((option) => option.textContent),
        ).toEqual(['Алгебра 8', 'Геометрія 8']);

        fireEvent.change(select, { target: { value: '2' } });

        expect(visits).toEqual([expect.objectContaining({ method: 'get', url: '/progress?course=2' })]);
    });

    it('без курсів пропонує приєднатися', () => {
        renderProgress({ courses: [], progress: null, selected: null });

        expect(screen.getByText('Ви ще не в курсі')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Приєднатися до курсу' }).getAttribute('href')).toBe('/join');
    });

    it('до першої оцінки — підказки замість графіка й тем', () => {
        renderProgress({
            progress: {
                ...PROGRESS,
                average: null,
                on_time: { on_time: 0, handed_in: 0, missed: 0, percent: null },
                topics: [],
                timeline: [],
                assignments: [],
            },
        });

        expect(screen.getByText('Ще немає оцінок')).toBeTruthy();
        expect(screen.getByText('Ще нічого не здано')).toBeTruthy();
        expect(screen.getByText('Графік зʼявиться після першої оцінки.')).toBeTruthy();
        expect(screen.getByText('Завдань ще не видавали.')).toBeTruthy();
    });
});

describe('Прогрес на картці учня', () => {
    beforeEach(() => {
        resetInertia();
    });

    it('викладач бачить прогрес, клітинки ведуть на екран перевірки', () => {
        setPage({ url: '/courses/7/students/21' });
        render(
            <ToastProvider>
                <Student
                    course={{ id: 7, title: 'Алгебра 8 клас' }}
                    progress={PROGRESS}
                    student={{ id: 50, user: { id: 21, name: 'Іван Коваль', email: 'i@example.com' }, group: null }}
                />
            </ToastProvider>,
        );

        expect(screen.getByRole('heading', { name: 'Прогрес', level: 2 })).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Дроби 1' }).getAttribute('href')).toBe('/review/31');
        // Нічого не здано — дивитися нічого: без посилання.
        expect(screen.queryByRole('link', { name: 'Рівняння 2' })).toBeNull();
    });

    it('без props прогресу секції немає', () => {
        setPage({ url: '/courses/7/students/21' });
        render(
            <ToastProvider>
                <Student
                    course={{ id: 7, title: 'Алгебра 8 клас' }}
                    student={{ id: 50, user: { id: 21, name: 'Іван Коваль', email: 'i@example.com' }, group: null }}
                />
            </ToastProvider>,
        );

        expect(screen.queryByRole('heading', { name: 'Прогрес' })).toBeNull();
    });
});
