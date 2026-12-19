// @vitest-environment jsdom
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { DataTable, SEARCH_DELAY_MS } from '@/components/DataTable/DataTable';
import { nextSort, withParams } from '@/components/DataTable/tableParams';
import { resetInertia, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const COLUMNS = [
    { key: 'name', label: 'Імʼя', primary: true, sortable: true },
    { key: 'email', label: 'Пошта' },
];

const ROWS = [
    { id: 1, name: 'Олена', email: 'olena@example.com' },
    { id: 2, name: 'Петро', email: 'petro@example.com' },
];

const paginator = (overrides = {}) => ({
    data: ROWS,
    current_page: 1,
    last_page: 1,
    per_page: 20,
    total: 2,
    ...overrides,
});

function renderTable(props = {}) {
    return render(
        <DataTable
            columns={COLUMNS}
            filterControls={[
                {
                    name: 'role',
                    label: 'Роль',
                    options: [
                        { value: 'teacher', label: 'Викладач' },
                        { value: 'student', label: 'Учень' },
                    ],
                },
            ]}
            filters={{ search: null, role: null }}
            label="Користувачі"
            paginator={paginator()}
            rows={ROWS}
            search="Пошук"
            sort={{ column: 'created_at', direction: 'desc' }}
            {...props}
        />,
    );
}

const lastGet = () => router.get.mock.calls.at(-1);

describe('DataTable', () => {
    beforeEach(() => {
        resetInertia();
        router.get.mockClear();
        setPage({ url: '/admin/users?role=teacher&page=2' });
    });

    afterEach(() => vi.useRealTimers());

    it('малює рядки й колонки з підписами для карток', () => {
        renderTable();

        const table = screen.getByRole('table', { name: 'Користувачі' });
        expect(within(table).getAllByRole('row')).toHaveLength(3);
        const cell = within(table).getByText('olena@example.com');
        expect(cell.getAttribute('data-label')).toBe('Пошта');
        expect(screen.getByText('Усього: 2')).toBeTruthy();
    });

    it('пошук іде в адресу після паузи, з рештою фільтрів і з першої сторінки', () => {
        vi.useFakeTimers();
        renderTable();

        fireEvent.change(screen.getByRole('searchbox', { name: 'Пошук' }), { target: { value: ' Оле ' } });
        expect(router.get).not.toHaveBeenCalled();

        act(() => vi.advanceTimersByTime(SEARCH_DELAY_MS));

        expect(lastGet()).toEqual([
            '/admin/users',
            { role: 'teacher', search: 'Оле' },
            { preserveScroll: true, preserveState: true, replace: true },
        ]);
        expect(router.get).toHaveBeenCalledTimes(1);
    });

    it('заголовок сортує: нова колонка — за зростанням, та сама — навпаки', () => {
        const { rerender } = renderTable();

        fireEvent.click(screen.getByRole('button', { name: 'Імʼя' }));
        expect(lastGet()[1]).toEqual({ role: 'teacher', sort: 'name', direction: 'asc' });

        rerender(
            <DataTable
                columns={COLUMNS}
                filters={{}}
                paginator={paginator()}
                rows={ROWS}
                search={false}
                sort={{ column: 'name', direction: 'asc' }}
            />,
        );

        const header = screen.getByRole('columnheader', { name: 'Імʼя' });
        expect(header.getAttribute('aria-sort')).toBe('ascending');

        fireEvent.click(within(header).getByRole('button'));
        expect(lastGet()[1]).toEqual({ role: 'teacher', sort: 'name', direction: 'desc' });
    });

    it('фільтр міняє параметр, а «Усі» його прибирає', () => {
        renderTable({ filters: { role: 'teacher' } });

        const select = screen.getByRole('combobox', { name: 'Роль' });
        expect(select.value).toBe('teacher');

        fireEvent.change(select, { target: { value: 'student' } });
        expect(lastGet()[1]).toEqual({ role: 'student' });

        fireEvent.change(select, { target: { value: '' } });
        expect(lastGet()[1]).toEqual({});
    });

    it('«Усі» з власним значенням пишеться в адресу (заявки: status=all)', () => {
        setPage({ url: '/admin/teacher-applications' });
        renderTable({
            filterControls: [
                {
                    name: 'status',
                    label: 'Статус',
                    allValue: 'all',
                    options: [{ value: 'pending', label: 'На розгляді' }],
                },
            ],
            filters: { status: 'pending' },
        });

        fireEvent.change(screen.getByRole('combobox', { name: 'Статус' }), { target: { value: 'all' } });
        expect(lastGet()[1]).toEqual({ status: 'all' });
    });

    it('сторінки: «Далі» й «Назад» міняють лише page', () => {
        renderTable({ paginator: paginator({ current_page: 2, last_page: 3, total: 45 }) });

        expect(screen.getByText('Сторінка 2 з 3')).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Далі' }));
        expect(lastGet()[1]).toEqual({ role: 'teacher', page: '3' });

        fireEvent.click(screen.getByRole('button', { name: 'Назад' }));
        expect(lastGet()[1]).toEqual({ role: 'teacher' });
    });

    it('без сторінок пагінатора немає', () => {
        renderTable();

        expect(screen.queryByRole('navigation', { name: 'Сторінки' })).toBeNull();
    });

    it('порожній список без фільтрів — свій текст', () => {
        setPage({ url: '/admin/users' });
        renderTable({
            rows: [],
            paginator: paginator({ data: [], total: 0 }),
            empty: { title: 'Користувачів поки немає' },
        });

        expect(screen.getByRole('heading', { name: 'Користувачів поки немає' })).toBeTruthy();
        expect(screen.queryByRole('table')).toBeNull();
    });

    it('порожній список з фільтром — «Нічого не знайдено» і скидання', () => {
        renderTable({ rows: [], paginator: paginator({ data: [], total: 0 }), filters: { role: 'teacher' } });

        expect(screen.getByRole('heading', { name: 'Нічого не знайдено' })).toBeTruthy();

        fireEvent.click(screen.getByRole('button', { name: 'Скинути фільтри' }));
        expect(lastGet()[1]).toEqual({});
        expect(visits.at(-1).url).toBe('/admin/users');
    });

    it('кнопки рядка — з actions', () => {
        renderTable({ actions: (row) => <button type="button">Змінити {row.name}</button> });

        expect(screen.getByRole('button', { name: 'Змінити Олена' })).toBeTruthy();
    });
});

describe('tableParams', () => {
    it('порожнє прибирає, зміна фільтра скидає сторінку', () => {
        const params = new URLSearchParams('search=a&page=3');

        expect(withParams(params, { search: '' }).toString()).toBe('');
        expect(withParams(params, { role: 'x' }).toString()).toBe('search=a&role=x');
        expect(withParams(params, { page: 1 }).toString()).toBe('search=a');
    });

    it('nextSort', () => {
        expect(nextSort(null, 'name')).toEqual({ column: 'name', direction: 'asc' });
        expect(nextSort({ column: 'name', direction: 'asc' }, 'name')).toEqual({ column: 'name', direction: 'desc' });
        expect(nextSort({ column: 'name', direction: 'desc' }, 'name')).toEqual({ column: 'name', direction: 'asc' });
    });
});
