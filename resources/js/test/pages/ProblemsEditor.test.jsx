// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Editor from '@/pages/Problems/Editor';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));
vi.mock('mathlive', () => ({ MathfieldElement: {} }));

const problem = (overrides = {}) => ({
    id: 5,
    title: 'Трикутник',
    subject: 'geometry',
    statement: 'Знайдіть кут $\\alpha$.',
    solution: null,
    answer_type: 'number',
    answer_spec: { value: '60', tolerance: 0 },
    default_points: 2,
    difficulty: 3,
    tags: ['кути'],
    is_archived: false,
    archived_at: null,
    figures: [],
    answer_locked: false,
    ...overrides,
});

const figure = (id) => ({ id, name: `f${id}`, url: `https://files.test/${id}.png`, mime_type: 'image/png' });

const lastVisit = () => visits.at(-1);

function renderEditor(props = {}) {
    const all = { problem: null, tags: ['дроби', 'кути'], ...props };
    const view = (next) => (
        <ToastProvider>
            <Editor {...all} {...next} />
        </ToastProvider>
    );
    const utils = render(view());

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

/** Набирає формулу в діалозі й вставляє її. */
async function insertFormula(latex) {
    fireEvent.click(screen.getByRole('button', { name: 'Вставити формулу' }));

    const dialog = screen.getByRole('dialog', { name: 'Вставити формулу' });
    const field = within(dialog).getByLabelText('Формула');

    // Поле оживає, коли MathLive завантажився: тоді в нього записується значення.
    await waitFor(() => expect(field.value).toBe(''));

    field.value = latex;
    fireEvent(field, new Event('input'));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Вставити' }));
}

describe('Редактор задачі', () => {
    beforeEach(() => {
        resetInertia();
        router.post.mockClear();
        setPage({
            url: '/problems/create',
            props: { auth: { user: { name: 'Наталія', email: 'teacher@example.com' }, roles: [], permissions: [] } },
        });
    });

    it('створює задачу з вибором відповіді й відкриває її на редагування', () => {
        const { rerenderWith } = renderEditor();

        expect(screen.getByRole('heading', { level: 1, name: 'Нова задача' })).toBeTruthy();
        expect(screen.getByRole('link', { name: /До банку задач/ }).getAttribute('href')).toBe('/problems');

        fireEvent.change(screen.getByLabelText('Текст умови'), {
            target: { value: 'Скільки буде $\\frac{1}{2}+\\frac{1}{2}$?' },
        });
        fireEvent.change(screen.getByLabelText('Тип відповіді'), { target: { value: 'choice' } });
        fireEvent.change(screen.getByLabelText('Варіант А'), { target: { value: '1' } });
        fireEvent.change(screen.getByLabelText('Варіант Б'), { target: { value: '2' } });
        fireEvent.click(screen.getByLabelText('Варіант А правильний'));
        fireEvent.change(screen.getByLabelText('Теги'), { target: { value: 'дроби' } });
        fireEvent.keyDown(screen.getByLabelText('Теги'), { key: 'Enter' });
        fireEvent.change(screen.getByLabelText('Складність'), { target: { value: '2' } });

        // Живий перегляд показує формулу й варіанти так, як побачить учень.
        const preview = screen.getByRole('complementary', { name: 'Попередній перегляд' });

        expect(preview.querySelector('.katex')).toBeTruthy();
        expect(within(preview).getByText('Б')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти задачу' }));

        expect(lastVisit()).toEqual({
            method: 'post',
            url: '/problems',
            data: {
                title: null,
                subject: 'algebra',
                statement: 'Скільки буде $\\frac{1}{2}+\\frac{1}{2}$?',
                solution: null,
                answer_type: 'choice',
                answer_spec: { options: ['1', '2'], correct: 0 },
                default_points: 1,
                difficulty: 2,
                tags: ['дроби'],
            },
        });

        // Сервер перекинув на /problems/9 — та сама сторінка, але вже задача.
        rerenderWith({
            problem: problem({
                id: 9,
                title: null,
                answer_type: 'choice',
                answer_spec: { options: ['1', '2'], correct: 0 },
            }),
        });

        expect(screen.getByRole('heading', { level: 1, name: 'Задача без назви' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Зберегти зміни' })).toBeTruthy();
        expect(screen.getByLabelText('Варіант А правильний').checked).toBe(true);
        expect(screen.getByRole('button', { name: 'Додати малюнок' })).toBeTruthy();
    });

    it('у новій задачі малюнки чекають на збереження', () => {
        renderEditor();

        expect(screen.getByText(/можна додати одразу після збереження/)).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Додати малюнок' })).toBeNull();
    });

    it('показує помилки сервера під полями відповіді українською', () => {
        renderEditor();

        respondWith(() => ({
            errors: {
                'answer_spec.value': 'Enter the answer as a number, a decimal or a fraction like 3/4.',
                default_points: 'The default points field is required.',
            },
        }));
        fireEvent.change(screen.getByLabelText('Текст умови'), { target: { value: 'Умова' } });
        fireEvent.change(screen.getByLabelText('Правильна відповідь'), { target: { value: 'два' } });
        fireEvent.change(screen.getByLabelText('Бали за замовчуванням'), { target: { value: '' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти задачу' }));

        expect(lastVisit().data).toMatchObject({ answer_spec: { value: 'два', tolerance: 0 }, default_points: null });
        expect(screen.getByText(/Введіть відповідь числом/)).toBeTruthy();
        expect(screen.getByText('Заповніть це поле.')).toBeTruthy();
        expect(screen.getByText('Перевірте поля, позначені червоним.')).toBeTruthy();

        // Змінив відповідь — стара помилка зникла, помилка балів лишилась.
        fireEvent.change(screen.getByLabelText('Правильна відповідь'), { target: { value: '2' } });

        expect(screen.queryByText(/Введіть відповідь числом/)).toBeNull();
        expect(screen.getByText('Заповніть це поле.')).toBeTruthy();
    });

    it('помилка без поля (відповідь виданої задачі) — загальним повідомленням', () => {
        renderEditor({ problem: problem() });

        respondWith(() => ({
            errors: {
                answer_spec:
                    'This problem is already in an issued assignment, so its answer cannot be changed. Duplicate it and change the copy.',
            },
        }));
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(screen.getByText(/тож тип і відповідь змінити не можна. Дублюйте її й змініть копію./)).toBeTruthy();

        fireEvent.change(screen.getByLabelText('Коротка назва'), { target: { value: 'Кут' } });

        expect(screen.queryByText(/Дублюйте її й змініть копію./)).toBeNull();
    });

    it('після збереження показує те, що зберіг сервер, а не введене', () => {
        renderEditor({ problem: problem() });

        fireEvent.change(screen.getByLabelText('Правильна відповідь'), { target: { value: ' − 3 / 4 ' } });
        respondWith(() => {
            setPage({ props: { problem: problem({ answer_spec: { value: '-3/4', tolerance: 0 } }) } });

            return {};
        });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(lastVisit()).toMatchObject({ method: 'put', url: '/problems/5' });
        expect(screen.getByLabelText('Правильна відповідь').value).toBe('-3/4');
    });

    it('помилка тегу показується під полем тегів', () => {
        renderEditor({ problem: problem() });

        respondWith(() => ({ errors: { 'tags.0': 'A tag must be at most 30 characters.' } }));
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(screen.getByText('Тег — не довше 30 символів.')).toBeTruthy();
        expect(screen.getByText('Перевірте поля, позначені червоним.')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Прибрати тег «кути»' }));

        expect(screen.queryByText('Тег — не довше 30 символів.')).toBeNull();
    });

    it('вставляє формулу з діалогу в місце курсора', async () => {
        renderEditor();

        const statement = screen.getByLabelText('Текст умови');

        fireEvent.change(statement, { target: { value: 'Обчисліть  .' } });
        statement.focus();
        statement.setSelectionRange(10, 10);
        fireEvent.select(statement);

        await insertFormula('\\sqrt{2}');

        expect(statement.value).toBe('Обчисліть $\\sqrt{2}$ .');
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('якщо курсор у полі не ставили, формула йде в кінець', async () => {
        renderEditor({ problem: problem({ statement: 'Знайдіть' }) });

        const statement = screen.getByDisplayValue('Знайдіть');

        await insertFormula('x^2');

        expect(statement.value).toBe('Знайдіть$x^2$');
    });

    it('редагує задачу, додає й видаляє малюнок', async () => {
        const { container, rerenderWith } = renderEditor({ problem: problem() });

        expect(screen.getByDisplayValue('Трикутник')).toBeTruthy();
        expect(screen.getByLabelText('Правильна відповідь').value).toBe('60');
        expect(screen.getByLabelText('Допустима похибка').value).toBe('');

        // Незбережену зміну завантаження малюнка не стирає.
        fireEvent.change(screen.getByLabelText('Коротка назва'), { target: { value: 'Кут' } });

        const input = container.querySelector('input[type="file"]');
        const file = new File(['png'], 'кут.png', { type: 'image/png' });

        fireEvent.change(input, { target: { files: [file] } });

        expect(lastVisit()).toEqual({ method: 'post', url: '/problems/5/figures', data: { file } });
        expect(router.post).toHaveBeenLastCalledWith(
            '/problems/5/figures',
            { file },
            expect.objectContaining({ forceFormData: true, preserveState: true }),
        );

        rerenderWith({ problem: problem({ figures: [figure(31)] }) });

        // Малюнок і в редакторі, і в живому перегляді.
        await waitFor(() => expect(screen.getAllByAltText('Малюнок 1')).toHaveLength(2));
        expect(screen.getByLabelText('Коротка назва').value).toBe('Кут');

        fireEvent.click(screen.getByRole('button', { name: 'Видалити малюнок 1' }));
        fireEvent.click(screen.getByRole('button', { name: 'Видалити малюнок' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(lastVisit()).toMatchObject({ method: 'delete', url: '/problems/5/figures/31' });

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(lastVisit()).toMatchObject({
            method: 'put',
            url: '/problems/5',
            data: expect.objectContaining({ title: 'Кут', answer_spec: { value: '60', tolerance: 0 }, tags: ['кути'] }),
        });
    });

    it('не відправляє на сервер файл недозволеного типу чи завеликий', () => {
        const { container } = renderEditor({ problem: problem() });
        const input = container.querySelector('input[type="file"]');

        fireEvent.change(input, { target: { files: [new File(['<svg/>'], 'a.svg', { type: 'image/svg+xml' })] } });

        expect(screen.getByText('Підходять лише малюнки PNG, JPG або WebP.')).toBeTruthy();

        const big = new File(['x'], 'big.png', { type: 'image/png' });

        Object.defineProperty(big, 'size', { value: 6 * 1024 * 1024 });
        fireEvent.change(input, { target: { files: [big] } });

        expect(screen.getByText('Малюнок завеликий: не більше 5 МБ.')).toBeTruthy();
        expect(visits).toHaveLength(0);
    });

    it('помилку завантаження з сервера показує українською', async () => {
        const { container } = renderEditor({ problem: problem() });

        respondWith(() => ({ errors: { file: 'A problem can have at most 3 images.' } }));
        fireEvent.change(container.querySelector('input[type="file"]'), {
            target: { files: [new File(['png'], 'a.png', { type: 'image/png' })] },
        });

        expect(await screen.findByText('До задачі можна додати не більше 3 малюнків.')).toBeTruthy();
    });

    it('після трьох малюнків кнопка неактивна', () => {
        renderEditor({ problem: problem({ figures: [1, 2, 3].map(figure) }) });

        expect(screen.getByRole('button', { name: 'Додати малюнок' }).disabled).toBe(true);
        expect(screen.getByText('Це максимум — 3 малюнки.')).toBeTruthy();
    });

    it('задача з виданого завдання: тип і відповідь заблоковані, умову змінити можна', () => {
        renderEditor({ problem: problem({ answer_locked: true }) });

        expect(screen.getByText(/Задача вже є у виданому завданні/)).toBeTruthy();
        expect(screen.getByLabelText('Тип відповіді').disabled).toBe(true);
        expect(screen.getByLabelText('Правильна відповідь').disabled).toBe(true);
        expect(screen.getByLabelText('Текст умови').disabled).toBe(false);
    });

    it('задача в архіві — підказка, як повернути', () => {
        renderEditor({ problem: problem({ is_archived: true }) });

        expect(screen.getByText(/Задача в архіві/)).toBeTruthy();
    });
});
