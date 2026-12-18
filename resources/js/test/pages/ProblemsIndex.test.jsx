// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Index from '@/pages/Problems/Index';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const problem = (overrides = {}) => ({
    id: 1,
    title: 'Дроби',
    subject: 'algebra',
    statement: 'Обчисліть $\\frac{1}{2} + \\frac{1}{4}$.',
    solution: 'Зводимо до спільного знаменника.',
    answer_type: 'number',
    answer_spec: { value: '3/4', tolerance: 0 },
    default_points: 2,
    difficulty: 2,
    tags: ['дроби'],
    is_archived: false,
    archived_at: null,
    figures: [],
    ...overrides,
});

const page = (data, overrides = {}) => ({
    data,
    current_page: 1,
    last_page: 1,
    per_page: 15,
    total: data.length,
    ...overrides,
});

const NO_FILTERS = { search: '', subject: '', answer_type: '', tags: [], archived: false };

const url = (query) => `/problems?${new URLSearchParams(query).toString()}`;
const lastVisit = () => visits.at(-1);

function renderBank(props = {}) {
    const all = { filters: NO_FILTERS, problems: page([problem()]), tags: ['дроби', 'кути'], ...props };
    const view = (next) => (
        <ToastProvider>
            <Index {...all} {...next} />
        </ToastProvider>
    );
    const utils = render(view());

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

describe('Банк задач', () => {
    beforeEach(() => {
        resetInertia();
        router.get.mockClear();
        router.post.mockClear();
        router.delete.mockClear();
        setPage({
            url: '/problems',
            props: { auth: { user: { name: 'Наталія', email: 'teacher@example.com' }, roles: [], permissions: [] } },
        });
    });

    it('показує задачі з формулами, позначками й тегами', () => {
        const { container } = renderBank({
            problems: page([problem(), problem({ id: 2, title: null, subject: 'geometry', tags: [] })]),
        });

        expect(screen.getByRole('heading', { level: 1, name: 'Банк задач' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Дроби' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Задача без назви' })).toBeTruthy();
        expect(screen.getByText('2 задачі')).toBeTruthy();
        expect(screen.getAllByText('Число', { selector: '.badge' })).toHaveLength(2);
        expect(screen.getByText('Геометрія', { selector: '.badge' })).toBeTruthy();
        expect(screen.getAllByText('2 бали', { selector: '.badge' })).toHaveLength(2);
        expect(within(screen.getByRole('list', { name: 'Теги' })).getByText('#дроби')).toBeTruthy();
        expect(container.querySelector('.problem-item .katex')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Змінити «Дроби»' }).getAttribute('href')).toBe('/problems/1');
        expect(screen.getByRole('link', { name: /Нова задача/ }).getAttribute('href')).toBe('/problems/create');
    });

    it('фільтри йдуть в адресу, пошук — із затримкою', async () => {
        const { rerenderWith } = renderBank();

        fireEvent.change(screen.getByLabelText('Предмет'), { target: { value: 'geometry' } });

        expect(lastVisit()).toMatchObject({ method: 'get', url: '/problems?subject=geometry' });
        expect(router.get).toHaveBeenLastCalledWith(
            '/problems?subject=geometry',
            {},
            expect.objectContaining({ preserveState: true, replace: false }),
        );

        rerenderWith({ filters: { ...NO_FILTERS, subject: 'geometry' } });
        fireEvent.change(screen.getByLabelText('Тег'), { target: { value: 'кути' } });

        expect(lastVisit().url).toBe(url('subject=geometry&tag=кути'));

        rerenderWith({ filters: { ...NO_FILTERS, subject: 'geometry', tags: ['кути'] } });
        const count = visits.length;

        fireEvent.change(screen.getByLabelText('Пошук у назві й умові'), { target: { value: ' кут' } });

        // Одразу після вводу запиту з пошуком ще немає.
        expect(visits).toHaveLength(count);
        expect(screen.getByLabelText('Пошук у назві й умові').value).toBe(' кут');

        await waitFor(() => expect(lastVisit().url).toBe(url('subject=geometry&tag=кути&search=кут')));
        expect(router.get).toHaveBeenLastCalledWith(expect.any(String), {}, expect.objectContaining({ replace: true }));

        // Сервер відповів — у полі те, що людина набрала, і повторного запиту немає.
        rerenderWith({ filters: { ...NO_FILTERS, search: 'кут', subject: 'geometry', tags: ['кути'] } });
        expect(screen.getByLabelText('Пошук у назві й умові').value).toBe(' кут');
        await new Promise((resolve) => setTimeout(resolve, 400));
        expect(visits).toHaveLength(count + 1);
    });

    it('фільтри з адреси відновлюються, скидання лишає тільки архів', () => {
        const filters = { ...NO_FILTERS, subject: 'geometry', search: 'кут', archived: true };
        const { rerenderWith } = renderBank({ filters, problems: page([]) });

        expect(screen.getByText('Нічого не знайдено')).toBeTruthy();
        expect(screen.getByLabelText('Предмет').value).toBe('geometry');
        expect(screen.getByLabelText('Пошук у назві й умові').value).toBe('кут');
        expect(screen.getByRole('tab', { name: 'Архів' }).getAttribute('aria-selected')).toBe('true');

        fireEvent.click(screen.getByRole('button', { name: 'Скинути фільтри' }));

        expect(lastVisit().url).toBe('/problems?archived=1');

        rerenderWith({ filters: { ...NO_FILTERS, archived: true }, problems: page([]) });

        expect(screen.getByLabelText('Пошук у назві й умові').value).toBe('');
        expect(screen.getByText('В архіві порожньо')).toBeTruthy();
    });

    it('тег з адреси, якого вже немає в банку, лишається у фільтрі', () => {
        renderBank({ filters: { ...NO_FILTERS, tags: ['старий'] } });

        expect(screen.getByLabelText('Тег').value).toBe('старий');
    });

    it('порожній банк підказує створити першу задачу', () => {
        renderBank({ problems: page([]) });

        expect(screen.getByText('Почніть з першої задачі')).toBeTruthy();
        expect(screen.getByRole('link', { name: /Створити задачу/ }).getAttribute('href')).toBe('/problems/create');
    });

    it('перегляд показує умову, правильну відповідь і розвʼязок', () => {
        renderBank({
            problems: page([problem({ answer_type: 'choice', answer_spec: { options: ['1', '2'], correct: 1 } })]),
        });

        fireEvent.click(screen.getByRole('button', { name: 'Дроби' }));

        const dialog = screen.getByRole('dialog', { name: 'Дроби' });

        expect(within(dialog).getByText('Правильна відповідь')).toBeTruthy();
        expect(within(dialog).getByText('правильна')).toBeTruthy();
        expect(within(dialog).getByText('Зводимо до спільного знаменника.')).toBeTruthy();
        expect(
            within(dialog)
                .getByRole('link', { name: /Змінити/ })
                .getAttribute('href'),
        ).toBe('/problems/1');
    });

    it('дублює задачу: сервер відкриває копію, помилка — тостом українською', async () => {
        renderBank();

        fireEvent.click(screen.getByRole('button', { name: 'Дублювати «Дроби»' }));

        expect(lastVisit()).toMatchObject({ method: 'post', url: '/problems/1/copies' });

        respondWith(() => ({ errors: { problem: 'This action is unauthorized.' } }));
        fireEvent.click(screen.getByRole('button', { name: 'Дублювати «Дроби»' }));

        expect(await screen.findByText('У вас немає прав на цю дію.')).toBeTruthy();
    });

    it('архівує, а в архіві — повертає й видаляє з підтвердженням', async () => {
        const { rerenderWith } = renderBank();

        fireEvent.click(screen.getByRole('button', { name: 'В архів «Дроби»' }));

        expect(lastVisit()).toMatchObject({ method: 'post', url: '/problems/1/archive' });

        fireEvent.click(screen.getByRole('tab', { name: 'Архів' }));

        expect(lastVisit()).toMatchObject({ method: 'get', url: '/problems?archived=1' });

        rerenderWith({ filters: { ...NO_FILTERS, archived: true }, problems: page([problem({ is_archived: true })]) });

        expect(screen.getByRole('button', { name: 'Повернути з архіву «Дроби»' })).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Дублювати «Дроби»' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Повернути з архіву «Дроби»' }));

        expect(lastVisit()).toMatchObject({ method: 'delete', url: '/problems/1/archive' });

        // Задача в завданнях — помилка лишається в діалозі.
        respondWith(() => ({ errors: { problem: 'This problem is used in assignments. Keep it in the archive.' } }));
        fireEvent.click(screen.getByRole('button', { name: 'Видалити «Дроби»' }));
        fireEvent.click(screen.getByRole('button', { name: 'Видалити задачу' }));

        const dialog = screen.getByRole('dialog', { name: 'Видалити «Дроби»?' });

        expect(await within(dialog).findByText(/Задача є в завданнях/)).toBeTruthy();

        respondWith(() => ({ flash: { toast: 'Задачу видалено' } }));
        fireEvent.click(within(dialog).getByRole('button', { name: 'Видалити задачу' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(lastVisit()).toMatchObject({ method: 'delete', url: '/problems/1' });
    });

    it('після архіву фокус переходить на сусідню задачу, а в порожньому списку — на панель', async () => {
        const second = problem({ id: 2, title: 'Кути' });
        const { container, rerenderWith } = renderBank({ problems: page([problem(), second]) });

        fireEvent.click(screen.getByRole('button', { name: 'В архів «Дроби»' }));
        rerenderWith({ problems: page([second]) });

        await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Кути' })));

        fireEvent.click(screen.getByRole('button', { name: 'В архів «Кути»' }));
        rerenderWith({ problems: page([]) });

        await waitFor(() => expect(document.activeElement).toBe(container.querySelector('.problems-panel')));
    });

    it('повернення з архіву з перегляду закриває діалог, а фокус не губиться', async () => {
        const archived = (overrides) => problem({ is_archived: true, ...overrides });
        const filters = { ...NO_FILTERS, archived: true };
        const { rerenderWith } = renderBank({
            filters,
            problems: page([archived(), archived({ id: 2, title: 'Кути' })]),
        });

        fireEvent.click(screen.getByRole('button', { name: 'Кути' }));
        fireEvent.click(
            within(screen.getByRole('dialog', { name: 'Кути' })).getByRole('button', { name: 'Повернути з архіву' }),
        );

        expect(lastVisit()).toMatchObject({ method: 'delete', url: '/problems/2/archive' });
        expect(screen.queryByRole('dialog')).toBeNull();

        rerenderWith({ filters, problems: page([archived()]) });

        await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Дроби' })));
    });

    it('коли остання сторінка спорожніла, повертає на попередню без «порожнього банку»', () => {
        const { rerenderWith } = renderBank({ problems: page([], { current_page: 2, last_page: 1, total: 1 }) });

        expect(screen.queryByText('Почніть з першої задачі')).toBeNull();
        expect(screen.getByText('Завантажуємо задачі…')).toBeTruthy();
        expect(lastVisit()).toMatchObject({ method: 'get', url: '/problems' });
        expect(router.get).toHaveBeenLastCalledWith('/problems', {}, expect.objectContaining({ replace: true }));

        rerenderWith({ problems: page([problem()]) });

        expect(screen.getByRole('button', { name: 'Дроби' })).toBeTruthy();
        expect(visits).toHaveLength(1);
    });

    it('з третьої порожньої сторінки — на останню наявну, фільтри лишаються', () => {
        renderBank({
            filters: { ...NO_FILTERS, subject: 'algebra' },
            problems: page([], { current_page: 3, last_page: 2, total: 16 }),
        });

        expect(lastVisit().url).toBe('/problems?subject=algebra&page=2');
    });

    it('сторінки списку', () => {
        renderBank({ problems: page([problem()], { last_page: 2, total: 16 }) });

        const pager = screen.getByRole('navigation', { name: 'Сторінки' });

        expect(within(pager).getByText('Сторінка 1 з 2')).toBeTruthy();
        expect(within(pager).getByRole('button', { name: 'Назад' }).disabled).toBe(true);

        fireEvent.click(within(pager).getByRole('button', { name: 'Далі' }));

        expect(lastVisit().url).toBe('/problems?page=2');
    });
});
