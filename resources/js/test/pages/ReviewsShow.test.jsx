// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { addComment } from '@/components/CommentThread/commentRequests';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Reviews/Show';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('mathlive', () => ({ MathfieldElement: {} }));
vi.mock('@/components/CommentThread/commentRequests', () => ({ addComment: vi.fn() }));

const TEACHER = { user: { id: 2, name: 'Наталія', email: 't@example.com' }, roles: ['teacher'], permissions: [] };

const SCALE = [
    { grade: 12, min: 96 },
    { grade: 10, min: 84 },
    { grade: 7, min: 60 },
    { grade: 4, min: 36 },
];

function review(overrides = {}) {
    return {
        id: 15,
        status: 'submitted',
        attempt: 1,
        is_late: false,
        submitted_at: '2026-12-05T10:00:00Z',
        graded_at: null,
        score: null,
        max_score: null,
        percent: null,
        grade_12: null,
        grade_block: null,
        return_block: null,
        answers_seen: false,
        student: { id: 7, name: 'Олена Коваль', group: { id: 1, name: '8-А', color: 'blue' } },
        assignment: {
            id: 3,
            title: 'Системи рівнянь',
            status: 'published',
            due_at: null,
            attempts_limit: 2,
            course: { id: 1, title: 'Алгебра 8 клас', status: 'active', grading_scale: SCALE },
        },
        problems: [
            {
                problem_id: 10,
                position: 0,
                points: 4,
                title: 'Сума дробів',
                statement: 'Обчисліть.',
                solution: null,
                answer_type: 'number',
                options: null,
                figures: [],
                correct_answer: { value: '3/4', tolerance: 0 },
                answer: {
                    value: '0.5',
                    photos: [],
                    auto_result: 'incorrect',
                    auto_points: 0,
                    teacher_points: null,
                    teacher_note: null,
                    points: 0,
                },
            },
            {
                problem_id: 11,
                position: 1,
                points: 6,
                title: 'Система',
                statement: 'Розвʼяжіть систему.',
                solution: null,
                answer_type: 'text',
                options: null,
                figures: [],
                correct_answer: { sample: 'x = 2, y = 3' },
                answer: {
                    value: 'x = 2, y = 3',
                    photos: [{ id: 5, name: 'хід', file_name: 'хід.jpg', url: 'https://files.test/1.jpg' }],
                    auto_result: 'needs_review',
                    auto_points: null,
                    teacher_points: null,
                    teacher_note: null,
                    points: 0,
                },
            },
        ],
        attempts: [{ id: 15, attempt: 1, status: 'submitted' }],
        ...overrides,
    };
}

const queueCard = (id, status = 'submitted') => ({
    id,
    status,
    attempt: 1,
    is_late: false,
    submitted_at: '2026-12-05T10:00:00Z',
    unchecked_count: 1,
    student: { id: id + 100, name: `Учень ${id}`, group: null },
    assignment: { id: 3, title: 'Системи рівнянь', due_at: null },
});

const COMMENT = {
    id: 1,
    submission_id: 15,
    attempt: 1,
    problem_id: 11,
    body: 'Помилка в знаку.',
    author: { id: 2, name: 'Наталія Петрівна' },
    is_staff: true,
    created_at: '2026-12-06T10:00:00Z',
};

function renderPage({ url = '/review/15', ...props } = {}) {
    setPage({ url, props: { auth: TEACHER } });
    const view = (next) => (
        <ToastProvider>
            <Show
                can={{ comment: true }}
                comments={[]}
                queue={[queueCard(15), queueCard(16)]}
                submission={review()}
                {...props}
                {...next}
            />
        </ToastProvider>
    );
    const utils = render(view({}));

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

const total = () => screen.getByRole('region', { name: 'Підсумок' });
const points = () => screen.getAllByLabelText(/Бал \(з/);

describe('Екран перевірки', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
        window.localStorage.clear();
    });

    it('показує роботу учня, автоперевірку й правильну відповідь', () => {
        renderPage();

        expect(screen.getByRole('heading', { name: 'Олена Коваль', level: 1 })).toBeTruthy();
        expect(screen.getByText('Алгебра 8 клас · Системи рівнянь')).toBeTruthy();
        expect(screen.getByText('Автоперевірка: неправильно')).toBeTruthy();
        expect(screen.getByText('Чекає вашої перевірки')).toBeTruthy();
        expect(screen.getByText('Правильна відповідь')).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Відкрити фото 1' })).toBeTruthy();
    });

    it('рахує живий підсумок і не дає оцінити, поки задача без балу', () => {
        renderPage();

        const grade = screen.getByRole('button', { name: 'Оцінити' });
        expect(grade.disabled).toBe(true);
        expect(within(total()).getByText('Без балу: 1 задача')).toBeTruthy();

        fireEvent.change(points()[0], { target: { value: '1,5' } });
        fireEvent.change(points()[1], { target: { value: '4,5' } });

        expect(
            within(total()).getByRole('img', { name: '6 з 10 балів, 60%, оцінка 7, достатній рівень' }),
        ).toBeTruthy();
        expect(grade.disabled).toBe(false);
    });

    it('не приймає бал, більший за задачу', () => {
        renderPage();

        fireEvent.change(points()[1], { target: { value: '7' } });

        expect(screen.getByText('Не більше 6.')).toBeTruthy();
        expect(screen.getByText('Виправте бали, щоб побачити підсумок')).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Оцінити' }).disabled).toBe(true);
        expect(screen.getByRole('button', { name: 'Повернути на доопрацювання' }).disabled).toBe(true);
    });

    it('зберігає бали й нотатки формою Inertia і веде до наступної здачі', () => {
        const { rerenderWith } = renderPage({ url: '/review/15?group=1' });

        fireEvent.change(points()[1], { target: { value: '6' } });
        fireEvent.change(screen.getAllByLabelText('Нотатка до задачі')[1], { target: { value: '  Чудово.  ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Оцінити' }));

        expect(visits).toEqual([
            expect.objectContaining({
                method: 'put',
                url: '/submissions/15/grade',
                data: {
                    problems: [
                        { problem_id: 10, teacher_points: null, teacher_note: null },
                        { problem_id: 11, teacher_points: 6, teacher_note: 'Чудово.' },
                    ],
                },
            }),
        ]);

        // Сервер повертає ту саму сторінку з оціненою здачею й чергою без неї.
        rerenderWith({
            queue: [queueCard(16)],
            submission: review({
                status: 'graded',
                graded_at: '2026-12-06T10:00:00Z',
                score: 6,
                max_score: 10,
                percent: 60,
                grade_12: 7,
                problems: review().problems.map((problem) =>
                    problem.problem_id === 11
                        ? { ...problem, answer: { ...problem.answer, teacher_points: 6, teacher_note: 'Чудово.' } }
                        : problem,
                ),
            }),
        });

        expect(screen.getByRole('button', { name: 'Оцінити знову' })).toBeTruthy();
        expect(points()[1].value).toBe('6');
        expect(screen.getByRole('link', { name: 'Наступна здача' }).getAttribute('href')).toBe('/review/16?group=1');
        expect(screen.getByRole('link', { name: 'До черги' }).getAttribute('href')).toBe('/courses/1/review?group=1');
    });

    it('«Наступна» йде власним порядком викладача', () => {
        window.localStorage.setItem('klitynka:review-order:2:1', JSON.stringify({ submitted: [17, 15, 16] }));
        renderPage({ queue: [queueCard(15), queueCard(16), queueCard(17)] });

        expect(screen.getByRole('link', { name: 'Наступна здача' }).getAttribute('href')).toBe('/review/16');
    });

    it('показує помилку сервера під потрібною задачею й не губить введене', async () => {
        respondWith(() => ({
            errors: { 'problems.1.teacher_points': 'Points cannot exceed the points for the problem.' },
        }));
        renderPage();

        fireEvent.change(points()[1], { target: { value: '5' } });
        fireEvent.click(screen.getByRole('button', { name: 'Оцінити' }));

        const second = screen.getAllByRole('article')[1];
        expect(await within(second).findByText('Бал не може бути більшим, ніж коштує задача.')).toBeTruthy();
        expect(points()[1].value).toBe('5');
    });

    it('показує помилку, для якої на екрані немає поля', async () => {
        respondWith(() => ({ errors: { 'problems.1.problem_id': 'The problem is not in this assignment.' } }));
        renderPage();

        fireEvent.change(points()[1], { target: { value: '6' } });
        fireEvent.click(screen.getByRole('button', { name: 'Оцінити' }));

        expect(await screen.findByText('Цієї задачі немає в завданні.')).toBeTruthy();
    });

    it('повертає на доопрацювання після підтвердження', async () => {
        const { rerenderWith } = renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Повернути на доопрацювання' }));
        const dialog = await screen.findByRole('dialog');
        expect(within(dialog).getByText(/Спроба 2 з 2/)).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Повернути на доопрацювання' }));

        await waitFor(() => expect(visits).toHaveLength(1));
        expect(visits[0]).toMatchObject({ method: 'post', url: '/submissions/15/return' });
        expect(visits[0].data.problems).toHaveLength(2);

        rerenderWith({
            queue: [queueCard(16)],
            submission: review({
                status: 'returned',
                grade_block: 'Only handed-in work can be reviewed.',
                return_block: 'Only handed-in work can be reviewed.',
            }),
        });

        expect(screen.getByText(/Цю спробу повернуто на доопрацювання/)).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Оцінити' })).toBeNull();
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('помилку повернення показує діалог', async () => {
        respondWith(() => ({ errors: { submission: 'No attempts left. The work cannot be returned.' } }));
        renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Повернути на доопрацювання' }));
        const dialog = await screen.findByRole('dialog');
        fireEvent.click(within(dialog).getByRole('button', { name: 'Повернути на доопрацювання' }));

        expect(await within(dialog).findByText('Спроби вичерпано — повернути роботу вже не можна.')).toBeTruthy();
    });

    it('попереджає в діалозі повернення, якщо учень уже бачить правильні відповіді', async () => {
        renderPage({ submission: review({ answers_seen: true }) });

        fireEvent.click(screen.getByRole('button', { name: 'Повернути на доопрацювання' }));

        expect(
            within(await screen.findByRole('dialog')).getByText(/Учень уже бачить правильні відповіді/),
        ).toBeTruthy();
    });

    it('вставляє швидкий коментар до задачі й надсилає його', async () => {
        vi.mocked(addComment).mockResolvedValue(COMMENT);
        renderPage();

        const problem = screen.getAllByRole('article')[1];
        fireEvent.click(within(problem).getByRole('button', { name: 'Помилка в знаку.' }));
        expect(within(problem).getByLabelText('Коментар до задачі').value).toBe('Помилка в знаку.');
        fireEvent.click(within(problem).getByRole('button', { name: 'Надіслати' }));

        await waitFor(() => expect(addComment).toHaveBeenCalledWith(15, 'Помилка в знаку.', 11));
        expect(await within(problem).findByText('Наталія Петрівна')).toBeTruthy();
        // Коментар — не візит Inertia: введені бали лишаються.
        expect(visits).toHaveLength(0);
    });

    it('показує, що коментарів забагато (429), і лишає текст', async () => {
        vi.mocked(addComment).mockRejectedValue(
            Object.assign(new Error('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.'), {
                status: 429,
                errors: {},
            }),
        );
        renderPage();

        const general = document.querySelector('.review-general');
        fireEvent.click(within(general).getByRole('button', { name: 'Коментар до роботи' }));
        fireEvent.change(within(general).getByLabelText('Коментар до роботи'), { target: { value: 'Гарно!' } });
        fireEvent.click(within(general).getByRole('button', { name: 'Надіслати' }));

        expect(await within(general).findByText('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.')).toBeTruthy();
        expect(within(general).getByLabelText('Коментар до роботи').value).toBe('Гарно!');
        expect(addComment).toHaveBeenCalledWith(15, 'Гарно!', null);
    });

    it('показує розмову з props', () => {
        renderPage({
            comments: [
                COMMENT,
                {
                    ...COMMENT,
                    id: 2,
                    problem_id: null,
                    body: 'Дякую!',
                    is_staff: false,
                    author: { id: 7, name: 'Олена Коваль' },
                },
            ],
        });

        const general = document.querySelector('.review-general');
        expect(within(general).getByText('Дякую!')).toBeTruthy();
        expect(
            within(screen.getAllByRole('article')[1]).getByText('Помилка в знаку.', { selector: '.comment-body' }),
        ).toBeTruthy();
    });

    it('без права коментувати (архівний курс) шаблонів і поля немає', () => {
        const base = review();
        renderPage({
            can: { comment: false },
            submission: review({
                status: 'graded',
                grade_block: 'The course is archived. Its work can no longer be reviewed.',
                return_block: 'The course is archived. Its work can no longer be reviewed.',
                assignment: { ...base.assignment, course: { ...base.assignment.course, status: 'archived' } },
            }),
        });

        expect(screen.getByText('Курс в архіві — перевіряти роботи вже не можна.')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Помилка в знаку.' })).toBeNull();
        expect(screen.queryByRole('button', { name: /Коментар до/ })).toBeNull();
    });
});
