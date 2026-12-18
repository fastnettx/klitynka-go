// @vitest-environment jsdom
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Courses/Show';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const topics = [
    { id: 1, course_id: 7, title: 'Лінійні рівняння', description: null, position: 1 },
    { id: 2, course_id: 7, title: 'Системи рівнянь', description: null, position: 2 },
    { id: 3, course_id: 7, title: 'Квадратні корені', description: null, position: 3 },
];

const course = (overrides = {}) => ({
    id: 7,
    title: 'Алгебра 8 клас',
    subject: 'algebra',
    grade_level: 8,
    description: 'Готуємося до ДПА.',
    color: null,
    status: 'active',
    teacher: { id: 1, name: 'Наталія Петрівна', avatar_url: null },
    my_role: 'teacher',
    students_count: 1,
    groups_count: 1,
    topics_count: 3,
    ...overrides,
});

const TEACHER_CAN = {
    update: true,
    archive: true,
    delete: true,
    manageTopics: true,
    viewMembers: true,
    manageMembers: true,
    viewStudents: true,
    manageStudents: true,
    manageInvites: true,
};

const ALL_TABS = ['overview', 'groups', 'individuals', 'staff', 'settings'];

const group = (overrides = {}) => ({
    id: 3,
    name: '8-А',
    color: 'blue',
    invite_code: 'K7M2QX',
    is_archived: false,
    students_count: 0,
    canRegenerate: true,
    students: [],
    ...overrides,
});

const topicTitles = () => [...document.querySelectorAll('.topic-title')].map((item) => item.textContent);

function renderShow(props = {}) {
    const all = { can: TEACHER_CAN, course: course(), tab: 'overview', tabs: ALL_TABS, topics, ...props };
    const utils = render(
        <ToastProvider>
            <Show {...all} />
        </ToastProvider>,
    );

    return {
        ...utils,
        rerenderWith: (next) =>
            utils.rerender(
                <ToastProvider>
                    <Show {...all} {...next} />
                </ToastProvider>,
            ),
    };
}

function stubClipboard() {
    const writeText = vi.fn().mockResolvedValue(undefined);

    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });

    return writeText;
}

describe('Сторінка курсу', () => {
    beforeEach(() => {
        resetInertia();
        router.put.mockClear();
        setPage({
            url: '/courses/7',
            props: { auth: { user: { name: 'Наталія', email: 'teacher@example.com' }, roles: [], permissions: [] } },
        });
    });

    afterEach(() => {
        delete navigator.clipboard;
    });

    it('учень бачить теми й свою групу без вкладок і без керування', () => {
        renderShow({
            can: {},
            course: course({ my_role: 'student', my_group: { id: 3, name: '8-А', color: 'blue' } }),
            tabs: ['overview'],
        });

        expect(screen.getByRole('heading', { level: 1, name: 'Алгебра 8 клас' })).toBeTruthy();
        expect(screen.getByText('Лінійні рівняння')).toBeTruthy();
        expect(screen.getByText('8-А')).toBeTruthy();
        expect(screen.getByText('Викладач: Наталія Петрівна')).toBeTruthy();
        expect(screen.queryByRole('navigation', { name: 'Розділи курсу' })).toBeNull();
        expect(screen.queryByRole('button', { name: /Видалити тему/ })).toBeNull();
        expect(screen.queryByLabelText('Нова тема')).toBeNull();
    });

    it('порожній курс: керівнику — підказка додати тему, учню — що тем ще немає', () => {
        const { unmount } = renderShow({ topics: [] });

        expect(screen.getByRole('heading', { name: 'Тем поки немає' })).toBeTruthy();
        expect(screen.getByText(/Додайте першу тему/)).toBeTruthy();
        unmount();

        renderShow({ can: {}, course: course({ my_role: 'student', my_group: null }), tabs: ['overview'], topics: [] });

        expect(screen.getByText('Викладач ще не додав тем до цього курсу.')).toBeTruthy();
        expect(screen.getByText('Індивідуально')).toBeTruthy();
    });

    it('викладач бачить усі вкладки курсу — посиланнями з ?tab=', () => {
        renderShow({ tab: 'groups', groups: [] });

        const nav = screen.getByRole('navigation', { name: 'Розділи курсу' });
        const links = within(nav).getAllByRole('link');

        expect(links.map((link) => link.textContent)).toEqual([
            'Огляд',
            'Групи',
            'Індивідуальні',
            'Викладачі',
            'Налаштування',
        ]);
        expect(links[1].getAttribute('href')).toBe('/courses/7?tab=groups');
        expect(links[1].getAttribute('aria-current')).toBe('page');
        expect(links[0].getAttribute('aria-current')).toBeNull();
    });

    it('асистент без обмежень бачить групи й індивідуальних учнів, але не налаштування', () => {
        renderShow({
            can: { manageTopics: true, viewMembers: true, viewStudents: true, manageInvites: true },
            course: course({ my_role: 'assistant', my_group_ids: [] }),
            tab: 'groups',
            tabs: ['overview', 'groups', 'individuals', 'staff'],
            groups: [group({ canRegenerate: true })],
        });

        const nav = screen.getByRole('navigation', { name: 'Розділи курсу' });

        expect(within(nav).getByRole('link', { name: 'Індивідуальні' })).toBeTruthy();
        expect(within(nav).queryByRole('link', { name: 'Налаштування' })).toBeNull();
        // Код копіює й оновлює, але групу не змінює й не створює.
        expect(screen.getByRole('button', { name: 'Скопіювати код групи «8-А»' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Оновити код групи «8-А»' })).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Змінити групу «8-А»' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Створити групу' })).toBeNull();
    });

    it('асистент, обмежений групами, не бачить вкладки індивідуальних учнів', () => {
        renderShow({
            can: { manageTopics: true, viewMembers: true, viewStudents: true },
            course: course({ my_role: 'assistant', my_group_ids: [3] }),
            tab: 'groups',
            tabs: ['overview', 'groups', 'staff'],
            groups: [],
        });

        const nav = screen.getByRole('navigation', { name: 'Розділи курсу' });

        expect(within(nav).queryByRole('link', { name: 'Індивідуальні' })).toBeNull();
        expect(screen.getByText('Викладач ще не доручив вам жодної групи.')).toBeTruthy();
    });

    it('викладач створює групу й оновлює її код', async () => {
        respondWith(() => ({ flash: { toast: 'Готово' } }));
        renderShow({ tab: 'groups', groups: [group()] });

        expect(screen.getByText(/1 група\. Учень вводить код групи/)).toBeTruthy();

        fireEvent.change(screen.getByLabelText('Назва групи'), { target: { value: ' 8-Б ' } });
        fireEvent.change(screen.getByLabelText('Колір'), { target: { value: 'green' } });
        fireEvent.click(screen.getByRole('button', { name: 'Створити групу' }));

        expect(visits[0]).toEqual({ method: 'post', url: '/courses/7/groups', data: { name: '8-Б', color: 'green' } });
        expect(screen.getByLabelText('Назва групи').value).toBe('');

        fireEvent.click(screen.getByRole('button', { name: 'Оновити код групи «8-А»' }));
        const dialog = screen.getByRole('dialog', { name: 'Оновити код групи «8-А»?' });

        expect(within(dialog).getByText(/Код K7M2QX одразу перестане працювати/)).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Оновити код' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[1]).toMatchObject({ method: 'post', url: '/groups/3/code' });
    });

    it('назва групи, що вже є, — помилка під полем українською', () => {
        respondWith(() => ({ errors: { name: 'A group with this name already exists in the course.' } }));
        renderShow({ tab: 'groups', groups: [group()] });

        fireEvent.change(screen.getByLabelText('Назва групи'), { target: { value: '8-А' } });
        fireEvent.click(screen.getByRole('button', { name: 'Створити групу' }));

        expect(screen.getByText('Група з такою назвою в курсі вже є.')).toBeTruthy();
    });

    it('після діалогу зміни групи фокус повертається на олівець', () => {
        renderShow({ tab: 'groups', groups: [group()] });

        const edit = screen.getByRole('button', { name: 'Змінити групу «8-А»' });

        edit.focus();
        fireEvent.click(edit);
        fireEvent.click(
            within(screen.getByRole('dialog', { name: 'Група «8-А»' })).getByRole('button', { name: 'Скасувати' }),
        );

        expect(document.activeElement).toBe(edit);

        edit.focus();
        fireEvent.click(edit);
        fireEvent.change(screen.getByDisplayValue('8-А'), { target: { value: '8-А1' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        expect(visits[0]).toEqual({ method: 'put', url: '/groups/3', data: { name: '8-А1', color: 'blue' } });
        expect(screen.queryByRole('dialog')).toBeNull();
        expect(document.activeElement).toBe(edit);
    });

    it('видалену групу замінює заголовок розділу як місце фокусу', async () => {
        const { rerenderWith } = renderShow({ tab: 'groups', groups: [group()] });
        const trash = screen.getByRole('button', { name: 'Видалити групу «8-А»' });

        trash.focus();
        fireEvent.click(trash);
        fireEvent.click(screen.getByRole('button', { name: 'Видалити групу' }));
        // Сервер повернув список без групи.
        rerenderWith({ tab: 'groups', groups: [] });

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[0]).toMatchObject({ method: 'delete', url: '/groups/3' });
        // Модальне вікно закривається асинхронно, тож фокус чекаємо, а не перевіряємо одразу.
        await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Групи курсу' })));
    });

    it('архівування групи з учнями переводить їх в обрану групу', () => {
        renderShow({
            tab: 'groups',
            groups: [group({ students_count: 2 }), group({ id: 4, name: '8-Б', invite_code: 'P3Q4RS' })],
        });

        fireEvent.click(screen.getByRole('button', { name: 'Перенести «8-А» в архів' }));
        const dialog = screen.getByRole('dialog', { name: 'Перенести «8-А» в архів?' });

        fireEvent.change(within(dialog).getByLabelText('Куди перевести учнів'), { target: { value: '4' } });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Перенести в архів' }));

        expect(visits[0]).toEqual({ method: 'post', url: '/groups/3/archive', data: { move_to_group_id: 4 } });
    });

    it('учні групи розгортаються з посиланням на картку учня', () => {
        renderShow({
            tab: 'groups',
            groups: [
                group({
                    students_count: 1,
                    students: [
                        {
                            id: 50,
                            user: { id: 21, name: 'Іван Коваль', email: 'ivan@example.com', avatar_url: null },
                            joined_at: '2026-09-01T10:00:00Z',
                        },
                    ],
                }),
            ],
        });

        const toggle = screen.getByRole('button', { name: 'Учні: 1' });

        fireEvent.click(toggle);

        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(screen.getByRole('link', { name: 'Іван Коваль' }).getAttribute('href')).toBe('/courses/7/students/21');
    });

    it('посилання для групи веде на екран вступу з кодом', async () => {
        const writeText = stubClipboard();

        renderShow({ tab: 'groups', groups: [group()] });
        fireEvent.click(screen.getByRole('button', { name: 'Скопіювати посилання для групи «8-А»' }));

        expect(await screen.findByText('Посилання скопійовано')).toBeTruthy();
        expect(writeText).toHaveBeenCalledWith(`${window.location.origin}/join?code=K7M2QX`);

        fireEvent.click(screen.getByRole('button', { name: 'Скопіювати код групи «8-А»' }));

        expect(await screen.findByText('Код K7M2QX скопійовано')).toBeTruthy();
    });

    it('без доступу до буфера пропонує скопіювати вручну', async () => {
        renderShow({ tab: 'groups', groups: [group()] });
        fireEvent.click(screen.getByRole('button', { name: 'Скопіювати код групи «8-А»' }));

        expect(await screen.findByText('Не вдалося скопіювати. Виділіть код і скопіюйте вручну.')).toBeTruthy();
    });

    it('нове запрошення показує код із кнопками «Скопіювати» і «Скопіювати посилання»', async () => {
        const writeText = stubClipboard();

        respondWith(() => ({ flash: { toast: 'Запрошення створено', invite_code: 'ABCD2345' } }));
        renderShow({ tab: 'individuals', individuals: [], invites: [] });

        expect(screen.getByRole('heading', { name: 'Індивідуальних учнів поки немає' })).toBeTruthy();

        fireEvent.change(screen.getByLabelText('Пошта учня'), { target: { value: ' ivan@example.com ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Створити запрошення' }));

        expect(visits[0]).toEqual({ method: 'post', url: '/courses/7/invites', data: { email: 'ivan@example.com' } });

        const alert = screen.getByText(/Код запрошення:/).closest('.alert');

        expect(within(alert).getByText('ABCD2345')).toBeTruthy();
        fireEvent.click(within(alert).getByRole('button', { name: 'Скопіювати посилання' }));

        expect(await screen.findByText('Посилання скопійовано')).toBeTruthy();
        expect(writeText).toHaveBeenCalledWith(`${window.location.origin}/join?code=ABCD2345`);

        fireEvent.click(within(alert).getByRole('button', { name: 'Скопіювати' }));

        expect(await screen.findByText('Код ABCD2345 скопійовано')).toBeTruthy();
    });

    it('запрошення без пошти надсилається порожнім тілом; статуси підписані', () => {
        renderShow({
            tab: 'individuals',
            individuals: [],
            invites: [
                {
                    id: 9,
                    code: 'QWER2345',
                    email: 'olia@example.com',
                    status: 'active',
                    expires_at: '2026-12-24T10:00:00Z',
                    used_at: null,
                    used_by: null,
                    created_at: '2026-12-17T10:00:00Z',
                },
                {
                    id: 8,
                    code: 'ZXCV6789',
                    email: null,
                    status: 'used',
                    expires_at: '2026-12-20T10:00:00Z',
                    used_at: '2026-12-15T10:00:00Z',
                    used_by: { id: 22, name: 'Оля', avatar_url: null },
                    created_at: '2026-12-13T10:00:00Z',
                },
            ],
        });

        expect(screen.getByText('Чинне')).toBeTruthy();
        expect(screen.getByText('Лише для olia@example.com')).toBeTruthy();
        expect(screen.getByText('Вступив(ла): Оля')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Відкликати запрошення ZXCV6789' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Створити запрошення' }));
        expect(visits[0]).toEqual({ method: 'post', url: '/courses/7/invites', data: {} });

        fireEvent.click(screen.getByRole('button', { name: 'Відкликати запрошення QWER2345' }));
        expect(visits[1]).toMatchObject({ method: 'delete', url: '/invites/9' });
    });

    it('викладач додає тему в кінець', () => {
        renderShow();

        fireEvent.click(screen.getByRole('button', { name: 'Додати тему' }));
        expect(screen.getByText('Введіть назву теми.')).toBeTruthy();
        expect(visits).toHaveLength(0);

        fireEvent.change(screen.getByLabelText('Нова тема'), { target: { value: '  Функції ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Додати тему' }));

        expect(visits[0]).toEqual({
            method: 'post',
            url: '/courses/7/topics',
            data: { title: 'Функції', description: null },
        });
        expect(screen.getByLabelText('Нова тема').value).toBe('');
    });

    it('перейменування теми зберігає опис і повертає фокус на олівець', () => {
        renderShow();

        fireEvent.click(screen.getByRole('button', { name: 'Перейменувати тему «Системи рівнянь»' }));
        const input = screen.getByLabelText('Нова назва теми «Системи рівнянь»');

        fireEvent.change(input, { target: { value: 'Системи лінійних рівнянь' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }));

        expect(visits[0]).toEqual({
            method: 'put',
            url: '/topics/2',
            data: { title: 'Системи лінійних рівнянь', description: null },
        });
        expect(document.activeElement).toBe(
            screen.getByRole('button', { name: 'Перейменувати тему «Системи рівнянь»' }),
        );
    });

    it('порядок тем повертається назад, якщо сервер відмовив', async () => {
        let pending;

        router.put.mockImplementationOnce((url, data, options) => {
            visits.push({ method: 'put', url, data });
            pending = options;
        });
        renderShow();

        fireEvent.click(screen.getByRole('button', { name: 'Опустити тему «Лінійні рівняння» нижче' }));

        // Порядок змінився одразу, ще до відповіді сервера.
        expect(topicTitles()).toEqual(['Системи рівнянь', 'Лінійні рівняння', 'Квадратні корені']);
        expect(visits[0]).toEqual({ method: 'put', url: '/courses/7/topic-order', data: { topic_ids: [2, 1, 3] } });

        act(() => {
            pending.onError({ topic_ids: 'The list must contain every topic of this course exactly once.' });
            pending.onFinish();
        });

        expect(topicTitles()).toEqual(['Лінійні рівняння', 'Системи рівнянь', 'Квадратні корені']);
        expect(await screen.findByText('Список тем застарів. Оновіть сторінку й спробуйте ще раз.')).toBeTruthy();
    });

    it('поки переміщення зберігається, наступне натискання не надсилає запит', () => {
        let pending;

        router.put.mockImplementationOnce((url, data, options) => {
            visits.push({ method: 'put', url, data });
            pending = options;
        });
        renderShow();

        const down = screen.getByRole('button', { name: 'Опустити тему «Лінійні рівняння» нижче' });

        down.focus();
        fireEvent.click(down);
        fireEvent.click(screen.getByRole('button', { name: 'Опустити тему «Системи рівнянь» нижче' }));

        expect(visits).toHaveLength(1);
        // Кнопку не вимикаємо: фокус лишається на стрілці.
        expect(down.disabled).toBe(false);

        act(() => {
            pending.onFinish();
        });
        fireEvent.click(screen.getByRole('button', { name: 'Опустити тему «Лінійні рівняння» нижче' }));

        expect(visits).toHaveLength(2);
        expect(visits[1].data).toEqual({ topic_ids: [2, 3, 1] });
    });

    it('свіжий список тем від сервера замінює оптимістичний порядок', () => {
        const { rerenderWith } = renderShow();

        fireEvent.click(screen.getByRole('button', { name: 'Підняти тему «Квадратні корені» вище' }));
        expect(topicTitles()).toEqual(['Лінійні рівняння', 'Квадратні корені', 'Системи рівнянь']);

        rerenderWith({ topics: [topics[2], topics[0], topics[1]] });

        expect(topicTitles()).toEqual(['Квадратні корені', 'Лінійні рівняння', 'Системи рівнянь']);
    });

    it('видалення теми — через підтвердження', async () => {
        renderShow();

        fireEvent.click(screen.getByRole('button', { name: 'Видалити тему «Системи рівнянь»' }));
        const dialog = screen.getByRole('dialog', { name: 'Видалити тему «Системи рівнянь»?' });

        expect(within(dialog).getByText('Тему буде видалено з курсу. Інші теми зсунуться вгору.')).toBeTruthy();
        fireEvent.click(within(dialog).getByRole('button', { name: 'Видалити тему' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[0]).toMatchObject({ method: 'delete', url: '/topics/2' });
    });

    it('викладачі: доступ асистента до груп і вилучення', async () => {
        renderShow({
            tab: 'staff',
            members: [
                {
                    id: 1,
                    user: { id: 1, name: 'Наталія Петрівна', email: 'teacher@example.com', avatar_url: null },
                    role: 'teacher',
                },
                {
                    id: 2,
                    user: { id: 5, name: 'Олег Іванович', email: 'oleg@example.com', avatar_url: null },
                    role: 'assistant',
                    group_ids: [3],
                },
            ],
            staffGroups: [
                { id: 3, name: '8-А', is_archived: false },
                { id: 4, name: '8-Б', is_archived: false },
                { id: 6, name: '7-В', is_archived: true },
            ],
        });

        expect(screen.getByText('Групи: 8-А')).toBeTruthy();
        expect(screen.getAllByRole('button', { name: 'Доступ' })).toHaveLength(1);

        const access = screen.getByRole('button', { name: 'Доступ' });

        access.focus();
        fireEvent.click(access);
        const dialog = screen.getByRole('dialog', { name: 'Доступ: Олег Іванович' });

        expect(within(dialog).queryByLabelText('7-В (в архіві)')).toBeNull();
        fireEvent.click(within(dialog).getByLabelText('8-Б'));
        fireEvent.click(within(dialog).getByRole('button', { name: 'Зберегти' }));

        expect(visits[0]).toEqual({ method: 'put', url: '/courses/7/members/5', data: { study_group_ids: [3, 4] } });
        expect(document.activeElement).toBe(access);

        fireEvent.click(screen.getByRole('button', { name: 'Вилучити Олег Іванович з курсу' }));
        fireEvent.click(screen.getByRole('button', { name: 'Вилучити з курсу' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[1]).toMatchObject({ method: 'delete', url: '/courses/7/members/5' });
    });

    it('асистента додають за поштою; відмову сервера видно під полем', () => {
        respondWith(() => ({ errors: { email: 'Nobody with this email is registered yet.' } }));
        renderShow({ tab: 'staff', members: [], staffGroups: [] });

        fireEvent.change(screen.getByLabelText('Пошта асистента'), { target: { value: 'new@example.com' } });
        fireEvent.click(screen.getByRole('button', { name: 'Додати асистента' }));

        expect(visits[0]).toEqual({ method: 'post', url: '/courses/7/members', data: { email: 'new@example.com' } });
        expect(screen.getByText(/Людини з такою поштою ще немає/)).toBeTruthy();
    });

    it('налаштування: зберегти, архівувати, видалити лише архівний', async () => {
        const { rerenderWith } = renderShow({ tab: 'settings' });

        fireEvent.change(screen.getByLabelText('Назва курсу'), { target: { value: 'Алгебра 9' } });
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(visits[0]).toEqual({
            method: 'put',
            url: '/courses/7',
            data: {
                title: 'Алгебра 9',
                subject: 'algebra',
                grade_level: 8,
                description: 'Готуємося до ДПА.',
                color: null,
            },
        });

        expect(screen.getByRole('button', { name: 'Видалити курс' }).disabled).toBe(true);
        fireEvent.click(screen.getByRole('button', { name: 'Перенести в архів' }));
        expect(visits[1]).toEqual({ method: 'put', url: '/courses/7/status', data: { status: 'archived' } });

        rerenderWith({ tab: 'settings', course: course({ status: 'archived' }) });

        expect(screen.getByRole('heading', { name: 'Курс в архіві' })).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Видалити курс' }));
        fireEvent.click(
            within(screen.getByRole('dialog', { name: 'Видалити курс «Алгебра 8 клас»?' })).getByRole('button', {
                name: 'Видалити курс',
            }),
        );

        await waitFor(() => expect(visits[2]).toMatchObject({ method: 'delete', url: '/courses/7' }));
    });

    it('викладач бачить завдання під темами з лічильником здач', () => {
        renderShow({
            can: { ...TEACHER_CAN, manageAssignments: true },
            assignments: [
                {
                    id: 11,
                    topic_id: 1,
                    title: 'Рівняння, ДЗ 1',
                    kind: 'homework',
                    status: 'published',
                    due_at: null,
                    problems_count: 4,
                    submissions_count: 12,
                    submitted_count: 3,
                },
                {
                    id: 12,
                    topic_id: 2,
                    title: 'Системи, чернетка',
                    kind: 'test',
                    status: 'draft',
                    due_at: null,
                    problems_count: 2,
                    submissions_count: 0,
                    submitted_count: 0,
                },
                {
                    id: 13,
                    topic_id: null,
                    title: 'Повторення',
                    kind: 'classwork',
                    status: 'closed',
                    due_at: null,
                    problems_count: 1,
                    submissions_count: 5,
                    submitted_count: 5,
                },
            ],
        });

        const published = screen.getByRole('link', { name: 'Рівняння, ДЗ 1' });

        expect(published.getAttribute('href')).toBe('/courses/7/assignments/11');
        expect(within(published.closest('li')).getByText('здали 3/12')).toBeTruthy();
        expect(
            within(screen.getByRole('link', { name: 'Системи, чернетка' }).closest('li')).getByText('2 задачі'),
        ).toBeTruthy();
        expect(within(screen.getByRole('region', { name: 'Без теми' })).getByText('Повторення')).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Нове завдання' }).getAttribute('href')).toBe(
            '/courses/7/assignments/new',
        );

        fireEvent.click(screen.getByRole('button', { name: 'Нове завдання в темі «Системи рівнянь»' }));
        expect(router.visit).toHaveBeenCalledWith('/courses/7/assignments/new?topic=2');
    });

    it('без права на завдання — ні списку, ні «Нове завдання»', () => {
        renderShow({ assignments: [] });

        expect(screen.queryByRole('link', { name: 'Нове завдання' })).toBeNull();
        expect(screen.queryByRole('button', { name: /Нове завдання в темі/ })).toBeNull();
    });

    it('у групі — «Нове завдання для групи»', () => {
        renderShow({ can: { ...TEACHER_CAN, manageAssignments: true }, tab: 'groups', groups: [group()] });

        expect(screen.getByRole('link', { name: 'Нове завдання для групи' }).getAttribute('href')).toBe(
            '/courses/7/assignments/new?group=3',
        );
    });
});
