// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { addComment } from '@/components/CommentThread/commentRequests';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Submissions/Show';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('mathlive', () => ({ MathfieldElement: {} }));
vi.mock('@/pages/Submissions/partials/answerRequests', () => ({
    deleteAnswerPhoto: vi.fn(),
    saveAnswer: vi.fn(),
    uploadAnswerPhoto: vi.fn(),
}));
vi.mock('@/components/CommentThread/commentRequests', () => ({ addComment: vi.fn() }));

const STUDENT = { user: { id: 5, name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] };
const PARENT = { user: { id: 50, name: 'Ірина', email: 'iryna@example.com' }, roles: ['parent'], permissions: [] };

const problem = (overrides) => ({
    title: null,
    statement: 'Умова',
    figures: [],
    options: null,
    correct_answer: null,
    previous: null,
    answer: { value: null, photos: [], result: null, points: null, teacher_note: null },
    ...overrides,
});

function submission(overrides = {}) {
    return {
        id: 15,
        status: 'in_progress',
        attempt: 1,
        is_late: false,
        is_missed: false,
        is_own: true,
        accepts_work: true,
        submitted_at: null,
        graded_at: null,
        score: null,
        max_score: null,
        percent: null,
        grade_12: null,
        instructions: 'Розвʼяжіть у зошиті.',
        show_answers_after: 'after_grade',
        answers_visible: false,
        previous_attempt: null,
        assignment: {
            id: 3,
            title: 'Дроби',
            kind: 'homework',
            status: 'published',
            due_at: '2099-12-20T16:00:00Z',
            allow_late: false,
            problems_count: 3,
            course: { id: 1, title: 'Алгебра 8 клас', subject: 'algebra', status: 'active' },
            topic: { id: 2, title: 'Дроби' },
        },
        problems: [
            problem({
                problem_id: 10,
                position: 0,
                points: 4,
                title: 'Сума дробів',
                answer_type: 'number',
                answer: { value: '0,7', photos: [], result: null, points: null, teacher_note: null },
            }),
            problem({ problem_id: 11, position: 1, points: 3, answer_type: 'choice', options: ['Один', 'Два'] }),
            problem({ problem_id: 12, position: 2, points: 5, answer_type: 'file' }),
        ],
        ...overrides,
    };
}

const teacherComment = (overrides = {}) => ({
    id: 1,
    submission_id: 15,
    attempt: 1,
    problem_id: 10,
    body: 'Скоротіть дріб.',
    author: { id: 2, name: 'Наталія Петрівна' },
    is_staff: true,
    created_at: '2026-12-06T10:00:00Z',
    ...overrides,
});

function renderPage(data, comments = [], auth = STUDENT) {
    setPage({ url: '/submissions/15', props: { auth } });

    return render(
        <ToastProvider>
            <Show comments={comments} submission={data} />
        </ToastProvider>,
    );
}

const graded = () =>
    submission({
        status: 'graded',
        accepts_work: false,
        submitted_at: '2026-12-05T10:00:00Z',
        score: 7,
        max_score: 12,
        percent: 58.33,
        grade_12: 6,
    });

describe('Коментарі в здачі учня', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
    });

    it('коментар викладача до задачі — червоною ручкою, учень відповідає', async () => {
        vi.mocked(addComment).mockResolvedValue(
            teacherComment({ id: 2, body: 'Дякую, виправлю.', is_staff: false, author: { id: 5, name: 'Олена' } }),
        );
        renderPage(graded(), [teacherComment()]);

        const problem = screen.getAllByRole('article')[0];
        const comment = within(problem).getByText('Скоротіть дріб.', { selector: '.comment-body' }).closest('li');
        expect(comment.className).toContain('is-staff');
        expect(within(comment).getByText('Наталія Петрівна')).toBeTruthy();

        fireEvent.click(within(problem).getByRole('button', { name: 'Відповісти' }));
        fireEvent.change(within(problem).getByLabelText('Відповісти'), { target: { value: ' Дякую, виправлю. ' } });
        fireEvent.click(within(problem).getByRole('button', { name: 'Надіслати' }));

        await waitFor(() => expect(addComment).toHaveBeenCalledWith(15, 'Дякую, виправлю.', 10));
        const reply = await within(problem).findByText('Дякую, виправлю.');
        expect(reply.closest('li').className).not.toContain('is-staff');
        expect(visits).toHaveLength(0);
    });

    it('задачі без коментарів не мають поля відповіді, а до роботи можна написати', () => {
        renderPage(graded());

        expect(screen.queryByRole('button', { name: 'Відповісти' })).toBeNull();
        expect(screen.getByText('Є питання щодо перевірки? Напишіть викладачу.')).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Написати викладачу' })).toBeTruthy();
    });

    it('під час розвʼязування коментарі теж видно й можна написати викладачу', async () => {
        vi.mocked(addComment).mockResolvedValue(
            teacherComment({
                id: 3,
                problem_id: null,
                body: 'Не розумію задачу 2.',
                is_staff: false,
                author: { id: 5, name: 'Олена' },
            }),
        );
        renderPage(submission(), [teacherComment()]);

        expect(screen.getByText('Є питання до завдання? Напишіть викладачу.')).toBeTruthy();
        expect(within(screen.getAllByRole('article')[0]).getByText('Скоротіть дріб.')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Написати викладачу' }));
        fireEvent.change(screen.getByLabelText('Написати викладачу'), { target: { value: 'Не розумію задачу 2.' } });
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати' }));

        await waitFor(() => expect(addComment).toHaveBeenCalledWith(15, 'Не розумію задачу 2.', null));
        expect(await screen.findByText('Не розумію задачу 2.', { selector: '.comment-body' })).toBeTruthy();
    });

    it('порожній коментар не надсилається', () => {
        renderPage(graded());

        fireEvent.click(screen.getByRole('button', { name: 'Написати викладачу' }));
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати' }));

        expect(screen.getByText('Напишіть коментар.')).toBeTruthy();
        expect(addComment).not.toHaveBeenCalled();
    });

    it('ліміт коментарів (429) показується під полем', async () => {
        vi.mocked(addComment).mockRejectedValue(
            Object.assign(new Error('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.'), {
                status: 429,
                errors: {},
            }),
        );
        renderPage(graded());

        fireEvent.click(screen.getByRole('button', { name: 'Написати викладачу' }));
        fireEvent.change(screen.getByLabelText('Написати викладачу'), { target: { value: 'Питання' } });
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати' }));

        expect(await screen.findByText('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.')).toBeTruthy();
        expect(screen.getByLabelText('Написати викладачу').value).toBe('Питання');
    });

    it('батьки й архівний курс — розмова лише для читання', () => {
        renderPage(submission({ accepts_work: false, is_own: false }), [teacherComment()], PARENT);

        expect(screen.getByText('Скоротіть дріб.', { selector: '.comment-body' })).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Відповісти' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Написати викладачу' })).toBeNull();
        expect(screen.getByText('Коментарів немає.')).toBeTruthy();
    });

    it('в архівному курсі писати не можна', () => {
        const base = graded();
        renderPage({
            ...base,
            assignment: { ...base.assignment, course: { ...base.assignment.course, status: 'archived' } },
        });

        expect(screen.queryByRole('button', { name: 'Написати викладачу' })).toBeNull();
    });
});
