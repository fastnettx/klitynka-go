// @vitest-environment jsdom
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { deleteAnswerPhoto, saveAnswer, uploadAnswerPhoto } from '@/pages/Submissions/partials/answerRequests';
import Show from '@/pages/Submissions/Show';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('mathlive', () => ({ MathfieldElement: {} }));
vi.mock('@/pages/Submissions/partials/answerRequests', () => ({
    deleteAnswerPhoto: vi.fn(),
    saveAnswer: vi.fn(),
    uploadAnswerPhoto: vi.fn(),
}));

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

function renderPage(data = submission(), auth = STUDENT) {
    setPage({ url: '/submissions/15', props: { auth } });
    const view = (next) => (
        <ToastProvider>
            <Show submission={next} />
        </ToastProvider>
    );
    const utils = render(view(data));

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

const fileInputs = (container) => container.querySelectorAll('input[type="file"]');

describe('Здача учня', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
        vi.mocked(saveAnswer).mockResolvedValue(null);
    });

    it('показує задачі з полями за типом і збереженою відповіддю', () => {
        renderPage();

        expect(screen.getByRole('heading', { name: 'Дроби', level: 1 })).toBeTruthy();
        expect(screen.getByLabelText('Відповідь до задачі 1').value).toBe('0,7');
        expect(screen.getByRole('radio', { name: /Два/ })).toBeTruthy();
        expect(screen.getByText('Сфотографуйте розвʼязок і додайте фото нижче.')).toBeTruthy();
        expect(screen.getByText('Відповіли на 1 з 3')).toBeTruthy();
        expect(screen.getByText('Розвʼяжіть у зошиті.')).toBeTruthy();
        expect(screen.getByText('Відповіді зберігаються самі')).toBeTruthy();
    });

    it('автозберігає відповідь, вибір — одразу', async () => {
        renderPage();

        fireEvent.click(screen.getByRole('radio', { name: /Два/ }));
        await waitFor(() => expect(saveAnswer).toHaveBeenCalledWith(15, 11, 1, undefined));

        fireEvent.change(screen.getByLabelText('Відповідь до задачі 1'), { target: { value: '0,75' } });
        await waitFor(() => expect(saveAnswer).toHaveBeenCalledWith(15, 10, '0,75', undefined), { timeout: 2000 });
        expect(await screen.findByText('Усе збережено')).toBeTruthy();
        // Автозбереження — не візит Inertia: props сторінки не перечитуються.
        expect(visits).toHaveLength(0);
    });

    it('показує, що не збереглося, і дає повторити', async () => {
        vi.mocked(saveAnswer).mockRejectedValueOnce(new Error('Немає звʼязку з сервером.'));
        renderPage();

        fireEvent.click(screen.getByRole('radio', { name: /Один/ }));

        expect(await screen.findByText(/Не збережено\. Немає звʼязку з сервером\./)).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Повторити' }));
        expect(await screen.findByText('Усе збережено')).toBeTruthy();
        expect(saveAnswer).toHaveBeenCalledTimes(2);
    });

    it('перед здачею називає задачі без відповіді, після — показує оцінку', async () => {
        respondWith(() => ({ flash: { toast: 'Роботу здано й оцінено' } }));
        const { rerenderWith } = renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Здати роботу' }));

        const dialog = await screen.findByRole('dialog', { name: 'Здати «Дроби»?' });
        expect(within(dialog).getByText('задача 2, задача 3')).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Здати роботу' }));

        await waitFor(() => expect(router.post).toHaveBeenCalled());
        expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/submissions/15/submit' });

        // Сервер повертає ту саму сторінку вже з оціненою роботою.
        setPage({ url: '/submissions/15', props: { auth: STUDENT }, flash: { toast: 'Роботу здано й оцінено' } });
        rerenderWith(
            submission({
                status: 'graded',
                accepts_work: false,
                submitted_at: '2026-12-06T10:00:00Z',
                score: 4,
                max_score: 12,
                percent: 33.33,
                grade_12: 3,
                problems: submission().problems.map((item, index) => ({
                    ...item,
                    answer: {
                        ...item.answer,
                        result: index === 0 ? 'correct' : 'incorrect',
                        points: index === 0 ? 4 : 0,
                    },
                })),
            }),
        );

        expect(await screen.findByText('Оцінка')).toBeTruthy();
        expect(screen.getByRole('img', { name: '4 з 12 балів, 33%, оцінка 3, початковий рівень' })).toBeTruthy();
        expect(screen.getAllByText('Правильно')).toHaveLength(1);
        expect(screen.getByText('Правильні відповіді зʼявляться, коли роботу оцінять.')).toBeTruthy();
        expect(await screen.findByText('Роботу здано й оцінено')).toBeTruthy();
    });

    it('помилка здачі лишається в діалозі', async () => {
        respondWith(() => ({ errors: { submission: 'The assignment is closed.' } }));
        renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Здати роботу' }));
        const dialog = await screen.findByRole('dialog', { name: 'Здати «Дроби»?' });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Здати роботу' }));

        expect(await within(dialog).findByText('Завдання закрите — здати його вже не можна.')).toBeTruthy();
    });

    it('додає й видаляє фото розвʼязку', async () => {
        vi.mocked(uploadAnswerPhoto).mockResolvedValue({ id: 70, name: 'фото', url: 'https://files.test/70.jpg' });
        vi.mocked(deleteAnswerPhoto).mockResolvedValue(null);
        const { container } = renderPage();

        fireEvent.change(fileInputs(container)[2], {
            target: { files: [new File(['x'], 'розвʼязок.jpg', { type: 'image/jpeg' })] },
        });

        expect(await screen.findByRole('button', { name: 'Фото 1 до задачі 3' })).toBeTruthy();
        expect(uploadAnswerPhoto).toHaveBeenCalledWith(15, 12, expect.any(File));
        expect(screen.getByText('Відповіли на 2 з 3')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Видалити фото 1 до задачі 3' }));
        await waitFor(() => expect(screen.queryByRole('button', { name: 'Фото 1 до задачі 3' })).toBeNull());
        expect(deleteAnswerPhoto).toHaveBeenCalledWith(15, 12, 70);
    });

    it('не приймає файл, що не є фото', async () => {
        const { container } = renderPage();

        fireEvent.change(fileInputs(container)[0], {
            target: { files: [new File(['<svg/>'], 'x.svg', { type: 'image/svg+xml' })] },
        });

        expect(await screen.findByText('Можна додати фото JPG, PNG або WebP.')).toBeTruthy();
        expect(uploadAnswerPhoto).not.toHaveBeenCalled();
    });

    it('пропущене завдання — лише для читання, з поясненням', () => {
        renderPage(submission({ accepts_work: false, is_missed: true }));

        expect(screen.getByText(/завдання пропущено/)).toBeTruthy();
        expect(screen.getByText('Пропущено')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Здати роботу' })).toBeNull();
        expect(screen.getByText('0,7')).toBeTruthy();
    });

    it('курс в архіві — недороблена робота лише для читання з поясненням', () => {
        renderPage(submission({ accepts_work: false }));

        expect(screen.getByText('Курс в архіві — здати роботу вже не можна.')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Здати роботу' })).toBeNull();
    });

    it('батьки бачать роботу дитини лише для читання', () => {
        renderPage(submission({ accepts_work: false, is_own: false }), PARENT);

        expect(screen.getByText('Роботу ще не здано.')).toBeTruthy();
        expect(screen.getByRole('link', { name: /До кабінету/ }).getAttribute('href')).toBe('/dashboard');
        expect(screen.getAllByText('Відповідь дитини')).toHaveLength(3);
        expect(screen.getByText('0,7')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Здати роботу' })).toBeNull();
        expect(screen.queryByRole('textbox')).toBeNull();
    });

    it('нездана робота дитини, яку ще можна здати, батькам — теж лише для читання', () => {
        renderPage(submission({ accepts_work: true, is_own: false }), PARENT);

        expect(screen.getByRole('link', { name: /До кабінету/ }).getAttribute('href')).toBe('/dashboard');
        expect(screen.getAllByText('Відповідь дитини')).toHaveLength(3);
        expect(screen.queryByRole('button', { name: 'Здати роботу' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Написати викладачу' })).toBeNull();
        expect(screen.queryByRole('textbox')).toBeNull();
    });

    it('учень, який водночас батьки, відкриває роботу дитини лише для читання', () => {
        renderPage(submission({ accepts_work: false, is_own: false }), { ...STUDENT, roles: ['student', 'parent'] });

        expect(screen.getByText('Роботу ще не здано.')).toBeTruthy();
        expect(screen.getAllByText('Відповідь дитини')).toHaveLength(3);
        expect(screen.queryByRole('textbox')).toBeNull();
    });

    it('поки фото завантажується, здати не можна', async () => {
        let finishUpload;
        vi.mocked(uploadAnswerPhoto).mockImplementation(() => new Promise((resolve) => (finishUpload = resolve)));
        const { container } = renderPage();

        fireEvent.change(fileInputs(container)[2], {
            target: { files: [new File(['x'], 'розвʼязок.jpg', { type: 'image/jpeg' })] },
        });

        expect(await screen.findByRole('button', { name: /Завантажуємо фото…/ })).toHaveProperty('disabled', true);

        await act(async () => finishUpload({ id: 71, name: 'фото', url: 'https://files.test/71.jpg' }));

        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'Здати роботу' })).toHaveProperty('disabled', false),
        );
    });

    it('перечитує здачу раніше, ніж протухнуть посилання на фото, не чіпаючи набраного', async () => {
        vi.useFakeTimers({ shouldAdvanceTime: true });
        const withPhoto = (url) =>
            submission({
                problems: [
                    problem({
                        problem_id: 10,
                        position: 0,
                        points: 4,
                        answer_type: 'number',
                        answer: { value: '1', photos: [{ id: 70, name: 'фото', url }], result: null, points: null },
                    }),
                ],
            });

        try {
            const { rerenderWith } = renderPage(withPhoto('https://files.test/70.jpg?old'));
            const thumb = () => screen.getByRole('button', { name: 'Фото 1 до задачі 1' }).querySelector('img');

            expect(thumb().getAttribute('src')).toContain('old');
            fireEvent.change(screen.getByLabelText('Відповідь до задачі 1'), { target: { value: '2,5' } });

            await act(() => vi.advanceTimersByTimeAsync(10 * 60 * 1000));

            expect(router.reload).toHaveBeenCalledWith({ only: ['submission'] });

            rerenderWith(withPhoto('https://files.test/70.jpg?new'));

            expect(thumb().getAttribute('src')).toContain('new');
            expect(screen.getByLabelText('Відповідь до задачі 1').value).toBe('2,5');
        } finally {
            vi.useRealTimers();
        }
    });

    it('показує правильні відповіді, коли їх уже можна бачити', () => {
        renderPage(
            submission({
                status: 'submitted',
                accepts_work: false,
                submitted_at: '2026-12-06T10:00:00Z',
                answers_visible: true,
                problems: [
                    problem({
                        problem_id: 10,
                        position: 0,
                        points: 4,
                        answer_type: 'number',
                        correct_answer: { value: '3/4', tolerance: 0 },
                    }),
                ],
            }),
        );

        expect(screen.getByText('Правильна відповідь')).toBeTruthy();
        expect(screen.getByText('3/4')).toBeTruthy();
        expect(screen.getByText(/Оцінку поставить викладач/)).toBeTruthy();
    });

    it('повернена робота: бали й нотатки попередньої спроби, без дедлайну', () => {
        const base = submission();
        renderPage(
            submission({
                attempt: 2,
                assignment: { ...base.assignment, due_at: '2026-12-01T16:00:00Z' },
                previous_attempt: { id: 14, attempt: 1, score: 4, max_score: 12, percent: 33.33, grade_12: 3 },
                problems: base.problems.map((item, index) => ({
                    ...item,
                    previous: { points: 0, teacher_note: index === 0 ? 'Скоротіть дріб.' : null },
                })),
            }),
        );

        expect(screen.getByText('Викладач повернув роботу на доопрацювання')).toBeTruthy();
        expect(screen.getByText('Повернуто')).toBeTruthy();
        expect(screen.getByText('Скоротіть дріб.')).toBeTruthy();
        expect(screen.getAllByText(/Викладач, попередня спроба/)[0].textContent).toContain('0 з 4');
        expect(screen.queryByText(/Дедлайн минув/)).toBeNull();
        expect(screen.getByText('доопрацювання — без дедлайну')).toBeTruthy();
    });

    it('оцінена робота показує нотатку викладача до задачі', () => {
        const base = submission();
        renderPage(
            submission({
                status: 'graded',
                accepts_work: false,
                submitted_at: '2026-12-05T10:00:00Z',
                score: 7,
                max_score: 12,
                percent: 58.33,
                grade_12: 6,
                problems: base.problems.map((item, index) =>
                    index === 0
                        ? {
                              ...item,
                              answer: {
                                  ...item.answer,
                                  result: 'incorrect',
                                  points: 1.5,
                                  teacher_note: 'Хід правильний.',
                              },
                          }
                        : item,
                ),
            }),
        );

        expect(screen.getByText('Хід правильний.')).toBeTruthy();
        expect(screen.getByText('1,5 з 4 бали')).toBeTruthy();
    });
});
