// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Editor from '@/pages/Assignments/Editor';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const TEACHER = { user: { id: 1, name: 'Наталія Петрівна' }, roles: ['teacher'], permissions: ['problems.create'] };

const course = { id: 7, title: 'Алгебра 8 клас' };
const topics = [
    { id: 1, title: 'Дроби' },
    { id: 2, title: 'Корені' },
];

const groups = [
    { id: 3, name: '8-А', color: 'blue', is_archived: false, students_count: 9 },
    { id: 4, name: '8-Б', color: 'green', is_archived: false, students_count: 3 },
];

const students = [
    { id: 31, name: 'Оля Коваль', avatar_url: null, group: null },
    { id: 32, name: 'Петро Іваненко', avatar_url: null, group: { id: 3, name: '8-А', color: 'blue' } },
];

const TEACHER_CAN = { issueToAnyone: true, update: true, delete: true };

const bankProblem = (id, overrides = {}) => ({
    id,
    title: `Задача ${id}`,
    statement: 'Обчисліть $\\frac{1}{2}+\\frac{1}{4}$.',
    answer_type: 'number',
    default_points: 2,
    ...overrides,
});

const bankPage = (data, page = 1, lastPage = 1) => ({ data, current_page: page, last_page: lastPage, per_page: 20 });

const assignment = (overrides = {}) => ({
    id: 21,
    course_id: 7,
    topic_id: 1,
    title: 'Дроби, ДЗ 1',
    instructions: null,
    kind: 'homework',
    status: 'draft',
    due_at: null,
    allow_late: false,
    attempts_limit: 1,
    show_answers_after: 'after_grade',
    published_at: null,
    closed_at: null,
    author: { id: 1, name: 'Наталія Петрівна' },
    problems: [
        { problem_id: 5, points: 3, problem: bankProblem(5) },
        { problem_id: 6, points: 2, problem: bankProblem(6, { answer_type: 'choice' }) },
    ],
    max_score: 5,
    targets: { course: false, group_ids: [3, 4], student_ids: [31] },
    recipients: { students: 13, groups: 2, individuals: 1 },
    submissions_count: 0,
    submitted_count: 0,
    ...overrides,
});

function renderEditor(props = {}, url = props.assignment ? '/courses/7/assignments/21' : '/courses/7/assignments/new') {
    setPage({ url, props: { auth: TEACHER } });
    const all = {
        assignment: null,
        can: TEACHER_CAN,
        course,
        defaults: { topic_id: null, group_id: null },
        groups,
        students,
        topics,
        ...props,
    };
    const view = (next) => (
        <ToastProvider>
            <Editor {...all} {...next} />
        </ToastProvider>
    );
    const utils = render(view());

    return { ...utils, rerenderWith: (next) => utils.rerender(view(next)) };
}

/** «Сервер»: банк задач на частковий перезапит, решта — успіх. */
function serveBank(pages) {
    respondWith(({ method, data }) =>
        method === 'reload' ? { props: { bank: pages[(data.bank_page ?? 1) - 1] } } : {},
    );
}

describe('Редактор завдання', () => {
    beforeEach(() => {
        resetInertia();
        vi.clearAllMocks();
        serveBank([bankPage([bankProblem(5), bankProblem(6, { default_points: 3 })])]);
    });

    it('викладач складає чернетку із задач банку, бачить суму балів і зберігає', async () => {
        renderEditor();

        fireEvent.change(screen.getByLabelText('Назва'), { target: { value: 'Дроби, ДЗ 1' } });
        fireEvent.change(screen.getByLabelText('Тема'), { target: { value: '1' } });

        fireEvent.click(screen.getByRole('button', { name: 'Додати задачі з банку' }));

        const dialog = await screen.findByRole('dialog', { name: 'Задачі з банку' });

        fireEvent.click(await within(dialog).findByRole('checkbox', { name: /Задача 5/ }));
        fireEvent.click(within(dialog).getByRole('checkbox', { name: /Задача 6/ }));
        fireEvent.click(within(dialog).getByRole('button', { name: 'Додати 2 задачі' }));

        expect(router.reload).toHaveBeenCalledWith(
            expect.objectContaining({ only: ['bank'], data: { bank_search: '', bank_page: 1 } }),
        );
        expect(screen.getByText(/2 задачі · разом/).textContent).toBe('2 задачі · разом 5 балів');

        fireEvent.change(screen.getByLabelText('Бали за задачу 1 «Задача 5»'), { target: { value: '4' } });

        expect(screen.getByText(/2 задачі · разом/).textContent).toBe('2 задачі · разом 7 балів');

        fireEvent.click(screen.getByRole('checkbox', { name: /^8-А/ }));
        fireEvent.click(screen.getByRole('button', { name: 'Зберегти чернетку' }));

        expect(visits.at(-1)).toEqual({
            method: 'post',
            url: '/courses/7/assignments',
            only: undefined,
            data: {
                title: 'Дроби, ДЗ 1',
                instructions: null,
                topic_id: 1,
                kind: 'homework',
                due_at: null,
                allow_late: false,
                attempts_limit: 1,
                show_answers_after: 'after_grade',
                problems: [
                    { problem_id: 5, points: 4 },
                    { problem_id: 6, points: 3 },
                ],
                targets: { course: false, group_ids: [3], student_ids: [] },
            },
        });
    });

    it('«Показати ще» дописує наступну сторінку банку до вже показаних', async () => {
        serveBank([bankPage([bankProblem(5)], 1, 2), bankPage([bankProblem(6)], 2, 2)]);
        renderEditor();

        fireEvent.click(screen.getByRole('button', { name: 'Додати задачі з банку' }));
        const dialog = await screen.findByRole('dialog', { name: 'Задачі з банку' });

        await within(dialog).findByRole('checkbox', { name: /Задача 5/ });
        fireEvent.click(within(dialog).getByRole('button', { name: 'Показати ще' }));

        expect(await within(dialog).findByRole('checkbox', { name: /Задача 6/ })).toBeTruthy();
        expect(within(dialog).getByRole('checkbox', { name: /Задача 5/ })).toBeTruthy();
        expect(within(dialog).queryByRole('button', { name: 'Показати ще' })).toBeNull();
        expect(router.reload).toHaveBeenLastCalledWith(
            expect.objectContaining({ data: { bank_search: '', bank_page: 2 } }),
        );
    });

    it('«Нове завдання для групи» одразу обирає групу й тему з адреси', () => {
        renderEditor({ defaults: { topic_id: 2, group_id: 4 } }, '/courses/7/assignments/new?group=4&topic=2');

        expect(screen.getByRole('checkbox', { name: /^8-Б/ }).checked).toBe(true);
        expect(screen.getByRole('checkbox', { name: /^8-А/ }).checked).toBe(false);
        expect(screen.getByLabelText('Тема').value).toBe('2');
    });

    it('видача: спершу зберігає, показує, кому дійде, і після видачі заморожує задачі', async () => {
        const { rerenderWith } = renderEditor({ assignment: assignment() });

        fireEvent.click(screen.getByRole('button', { name: 'Видати завдання' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'put',
            url: '/assignments/21',
            data: expect.objectContaining({ title: 'Дроби, ДЗ 1', intent: 'publish' }),
        });
        expect(screen.queryByRole('dialog')).toBeNull();

        // Сервер зберіг і відкрив ту саму чернетку з `?publish=1`.
        setPage({ url: '/courses/7/assignments/21?publish=1', props: { auth: TEACHER } });
        rerenderWith({ assignment: assignment() });

        const dialog = await screen.findByRole('dialog', { name: 'Видати «Дроби, ДЗ 1»?' });

        expect(within(dialog).getByText('Отримають 13 учнів: 12 у 2 групах і 1 індивідуальний.')).toBeTruthy();
        await waitFor(() =>
            expect(router.replace).toHaveBeenCalledWith(expect.objectContaining({ url: '/courses/7/assignments/21' })),
        );

        fireEvent.click(within(dialog).getByRole('button', { name: 'Видати завдання' }));

        await waitFor(() => expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/assignments/21/publish' }));

        rerenderWith({
            assignment: assignment({
                status: 'published',
                published_at: '2026-12-06T10:00:00Z',
                submissions_count: 13,
            }),
        });

        expect(await screen.findByText('Видано')).toBeTruthy();
        expect(screen.queryByRole('dialog')).toBeNull();
        expect(screen.getByText('здали 0/13')).toBeTruthy();
        expect(screen.getByLabelText('Бали за задачу 1 «Задача 5»').disabled).toBe(true);
        expect(screen.queryByRole('button', { name: 'Додати задачі з банку' })).toBeNull();
        expect(screen.queryByRole('button', { name: /Перемістити задачу/ })).toBeNull();
        expect(screen.getByLabelText('Тип').disabled).toBe(true);
        expect(screen.getByLabelText('Назва').disabled).toBe(false);
    });

    it('нова чернетка з «Видати» відкривається з підтвердженням', () => {
        renderEditor({ assignment: assignment() }, '/courses/7/assignments/21?publish=1');

        expect(screen.getByRole('dialog', { name: 'Видати «Дроби, ДЗ 1»?' })).toBeTruthy();
    });

    it('після видачі отримувачів можна лише додати', () => {
        renderEditor({
            assignment: assignment({
                status: 'published',
                targets: { course: false, group_ids: [3], student_ids: [] },
            }),
        });

        const issuedGroup = screen.getByRole('checkbox', { name: /^8-А/ });

        expect(issuedGroup.checked).toBe(true);
        expect(issuedGroup.disabled).toBe(true);

        fireEvent.click(screen.getByRole('checkbox', { name: /^8-Б/ }));

        expect(screen.getByText('Нові отримувачі отримають завдання одразу після збереження.')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(visits.at(-1)).toMatchObject({
            method: 'put',
            url: '/assignments/21',
            data: expect.objectContaining({
                targets: { course: false, group_ids: [3, 4], student_ids: [] },
                problems: [
                    { problem_id: 5, points: 3 },
                    { problem_id: 6, points: 2 },
                ],
            }),
        });
        expect(visits.at(-1).data.intent).toBeUndefined();
    });

    it('видане завдання закривається після підтвердження', async () => {
        const { rerenderWith } = renderEditor({ assignment: assignment({ status: 'published' }) });

        fireEvent.click(screen.getByRole('button', { name: 'Закрити завдання' }));
        fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Закрити завдання' }));

        await waitFor(() => expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/assignments/21/close' }));

        rerenderWith({ assignment: assignment({ status: 'closed' }) });

        expect(await screen.findByText('Закрито')).toBeTruthy();
        expect(screen.getByRole('checkbox', { name: /^8-Б/ }).disabled).toBe(true);
        expect(screen.getByText('Завдання закрите — нових отримувачів додати не можна.')).toBeTruthy();
    });

    it('помилка видачі стає біля «Кому видати»', async () => {
        respondWith(({ url }) =>
            url === '/assignments/21/publish' ? { errors: { targets: 'Choose who gets the assignment.' } } : {},
        );
        renderEditor({ assignment: assignment() }, '/courses/7/assignments/21?publish=1');

        fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Видати завдання' }));

        expect(await screen.findByText('Оберіть, кому видати завдання.')).toBeTruthy();
        expect(screen.getByText('Перевірте поля, позначені червоним.')).toBeTruthy();
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('бізнес-помилка без поля — окремим повідомленням під формою', () => {
        respondWith(() => ({ errors: { assignment: 'The assignment is closed. Recipients cannot be added.' } }));
        renderEditor({ assignment: assignment({ status: 'published' }) });

        fireEvent.click(screen.getByRole('button', { name: 'Зберегти зміни' }));

        expect(screen.getByText('Завдання закрите — нових отримувачів додати не можна.')).toBeTruthy();
    });

    it('без задач видати не можна: підказка одразу, без запиту', () => {
        renderEditor({ assignment: assignment({ problems: [], max_score: 0 }) });

        fireEvent.click(screen.getByRole('button', { name: 'Видати завдання' }));

        expect(screen.getAllByText('Додайте хоча б одну задачу.').length).toBeGreaterThan(0);
        expect(visits).toHaveLength(0);
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('групу, яку заархівували після збереження чернетки, можна зняти', () => {
        renderEditor({
            assignment: assignment({ targets: { course: false, group_ids: [3], student_ids: [] } }),
            groups: [{ ...groups[0], is_archived: true }, groups[1]],
        });

        const archived = screen.getByRole('checkbox', { name: /^8-А.*в архіві/ });

        expect(archived.disabled).toBe(false);
        fireEvent.click(archived);
        expect(screen.queryByRole('checkbox', { name: /^8-А/ })).toBeNull();
    });

    it('чернетку можна видалити', async () => {
        renderEditor({ assignment: assignment() });

        fireEvent.click(screen.getByRole('button', { name: 'Видалити чернетку' }));
        fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Видалити чернетку' }));

        await waitFor(() => expect(visits.at(-1)).toMatchObject({ method: 'delete', url: '/assignments/21' }));
    });

    it('асистент, обмежений групами, видає лише своїм групам', () => {
        renderEditor({ can: { issueToAnyone: false }, groups: [groups[0]], students: null });

        expect(screen.getByRole('checkbox', { name: /^8-А/ })).toBeTruthy();
        expect(screen.queryByRole('checkbox', { name: 'Весь курс' })).toBeNull();
        expect(screen.queryByText('Окремі учні')).toBeNull();
    });

    it('«Весь курс» ховає вибір груп і учнів', () => {
        renderEditor();

        expect(screen.getByText('Оля Коваль')).toBeTruthy();
        fireEvent.click(screen.getByRole('checkbox', { name: /Весь курс/ }));

        expect(screen.queryByText('Групи')).toBeNull();
        expect(screen.queryByText('Окремі учні')).toBeNull();
    });
});
