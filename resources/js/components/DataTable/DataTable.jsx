import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '../Button/Button';
import { EmptyState } from '../EmptyState/EmptyState';
import { Icon } from '../Icon/Icon';
import { Input } from '../Input/Input';
import { Select } from '../Select/Select';
import { hasActiveFilters, nextSort, paramsFromUrl, pathFromUrl, withParams } from './tableParams';
import './DataTable.css';

export const SEARCH_DELAY_MS = 300;

const ARIA_SORT = { asc: 'ascending', desc: 'descending' };

/** Значення фільтра з props → значення select: немає — «Усі», так/ні — `1`/`0`. */
function filterValue(value, allValue) {
    if (value === null || value === undefined || value === '') {
        return allValue;
    }

    if (typeof value === 'boolean') {
        return value ? '1' : '0';
    }

    return String(value);
}

function SortHeader({ column, onSort, sort }) {
    const direction = sort?.column === column.key ? sort.direction : null;

    return (
        <th aria-sort={direction ? ARIA_SORT[direction] : undefined} scope="col">
            <button className="data-table-sort" onClick={() => onSort(column.key)} type="button">
                <span>{column.label}</span>
                <Icon
                    className={direction ? 'data-table-sort-icon is-active' : 'data-table-sort-icon'}
                    name={direction === 'desc' ? 'arrowDown' : 'arrowUp'}
                    size={14}
                />
            </button>
        </th>
    );
}

/**
 * Пошук з паузою: у адресу йде не кожна літера, а те, на чому людина зупинилась.
 * Поле показує набране, поки адреса змінюється від нього самого; якщо адреса
 * змінилась інакше (кнопка «назад», «Скинути фільтри») — поле бере значення з неї.
 */
function useSearchDraft(current, onSearch) {
    const [draft, setDraft] = useState({ value: current, synced: current, sent: null });
    // Таймер викликає останню версію обробника, а сам ефект від неї не залежить.
    const onSearchRef = useRef(onSearch);

    useEffect(() => {
        onSearchRef.current = onSearch;
    });

    if (draft.synced !== current) {
        const keep = current === draft.sent || current === draft.value.trim();

        setDraft({ value: keep ? draft.value : current, synced: current, sent: keep ? draft.sent : null });
    }

    useEffect(() => {
        const value = draft.value.trim();

        if (value === current || value === draft.sent) {
            return undefined;
        }

        const timer = setTimeout(() => {
            setDraft((state) => ({ ...state, sent: value }));
            onSearchRef.current(value);
        }, SEARCH_DELAY_MS);

        return () => clearTimeout(timer);
    }, [current, draft.sent, draft.value]);

    return [draft.value, (value) => setDraft((state) => ({ ...state, value }))];
}

/**
 * Таблиця адмінки: колонки, пошук, фільтри, сортування заголовками, сторінки й
 * порожній стан. Увесь стан — у адресі сторінки: кожна зміна — `router.get` з
 * `preserveState` (поле пошуку не губить фокус) і `replace` (історія не
 * забивається кожною літерою). На вузькому екрані рядки стають картками.
 *
 * - `columns`: `[{ key, label, render?(row), sortable?, primary?, wide? }]` — `wide` дає колонці
 *   мінімальну ширину на широкому екрані; `primary`
 *   стає заголовком картки на телефоні;
 * - `rows` — рядки поточної сторінки; `paginator` — пагінатор сервера
 *   (`current_page`, `last_page`, `total`) або нічого, якщо список без сторінок;
 * - `filters` — поточні значення з props (`search` і фільтри), `sort` — `{ column, direction }`;
 * - `filterControls`: `[{ name, label, options, allLabel = 'Усі', allValue = '' }]`
 *   (`allValue` — значення пункту «Усі», якщо без параметра сервер ставить свій фільтр);
 * - `search` — підпис поля пошуку або `false`, якщо пошуку немає;
 * - `actions(row)` — кнопки рядка; `empty` — `{ title, text }` для порожнього списку.
 */
export function DataTable({
    actions,
    columns,
    empty = { title: 'Тут поки порожньо' },
    filterControls = [],
    filters = {},
    label,
    paginator,
    rowKey = 'id',
    rows = [],
    search = 'Пошук',
    sort,
}) {
    const { url } = usePage();
    const path = pathFromUrl(url);
    const params = paramsFromUrl(url);

    const go = (changes) => {
        router.get(path, Object.fromEntries(withParams(params, changes)), {
            preserveScroll: true,
            preserveState: true,
            replace: true,
        });
    };

    const [searchValue, setSearchValue] = useSearchDraft(filters.search ?? '', (value) =>
        go({ search: value }),
    );

    const sortable = columns.filter((column) => column.sortable);
    const filterNames = [...(search ? ['search'] : []), ...filterControls.map((control) => control.name)];
    const isFiltered = hasActiveFilters(params, filterNames);
    const lastPage = Math.max(1, paginator?.last_page ?? 1);
    const page = paginator?.current_page ?? 1;

    const changeSort = (column) => {
        const next = nextSort(sort, column);

        go({ sort: next.column, direction: next.direction });
    };

    const changeMobileSort = (value) => {
        const [column, direction] = value.split(':');

        go({ sort: column || '', direction: direction || '' });
    };

    const resetFilters = () => {
        setSearchValue('');
        go(Object.fromEntries(filterNames.map((name) => [name, ''])));
    };

    const hasToolbar = search || filterControls.length > 0 || sortable.length > 0;

    return (
        <div className="data-table">
            {hasToolbar && (
                <div className="data-table-toolbar">
                    {search && (
                        <div className="data-table-search">
                            <Input
                                hideLabel
                                label={search}
                                onChange={(event) => setSearchValue(event.target.value)}
                                placeholder={search}
                                type="search"
                                value={searchValue}
                            />
                        </div>
                    )}
                    {filterControls.map((control) => (
                        <div className="data-table-filter" key={control.name}>
                            <Select
                                label={control.label}
                                onChange={(event) => go({ [control.name]: event.target.value })}
                                value={filterValue(filters[control.name], control.allValue ?? '')}
                            >
                                <option value={control.allValue ?? ''}>{control.allLabel ?? 'Усі'}</option>
                                {control.options.map((option) => (
                                    <option key={option.value} value={String(option.value)}>
                                        {option.label}
                                    </option>
                                ))}
                            </Select>
                        </div>
                    ))}
                    {sortable.length > 0 && (
                        <div className="data-table-filter data-table-mobile-sort">
                            <Select
                                label="Сортування"
                                onChange={(event) => changeMobileSort(event.target.value)}
                                value={
                                    sort?.column && sortable.some((column) => column.key === sort.column)
                                        ? `${sort.column}:${sort.direction}`
                                        : ''
                                }
                            >
                                <option value="">Як є</option>
                                {sortable.flatMap((column) => [
                                    <option key={`${column.key}:asc`} value={`${column.key}:asc`}>
                                        {column.label} — за зростанням
                                    </option>,
                                    <option key={`${column.key}:desc`} value={`${column.key}:desc`}>
                                        {column.label} — за спаданням
                                    </option>,
                                ])}
                            </Select>
                        </div>
                    )}
                </div>
            )}

            {rows.length === 0 ? (
                isFiltered ? (
                    <EmptyState
                        action={
                            <Button onClick={resetFilters} variant="ghost">
                                Скинути фільтри
                            </Button>
                        }
                        title="Нічого не знайдено"
                    >
                        Змініть пошук або фільтри.
                    </EmptyState>
                ) : (
                    <EmptyState title={empty.title}>{empty.text}</EmptyState>
                )
            ) : (
                <div className="data-table-scroll">
                    <table aria-label={label} className="data-table-table">
                        <thead>
                            <tr>
                                {columns.map((column) =>
                                    column.sortable ? (
                                        <SortHeader column={column} key={column.key} onSort={changeSort} sort={sort} />
                                    ) : (
                                        <th key={column.key} scope="col">
                                            {column.label}
                                        </th>
                                    ),
                                )}
                                {actions && (
                                    <th scope="col">
                                        <span className="visually-hidden">Дії</span>
                                    </th>
                                )}
                            </tr>
                        </thead>
                        <tbody>
                            {rows.map((row) => {
                                const rowActions = actions?.(row);

                                return (
                                    <tr key={row[rowKey]}>
                                        {columns.map((column) => (
                                            <td
                                                className={[column.primary && 'is-primary', column.wide && 'is-wide'].filter(Boolean).join(' ') || undefined}
                                                data-label={column.label}
                                                key={column.key}
                                            >
                                                {column.render ? column.render(row) : (row[column.key] ?? '—')}
                                            </td>
                                        ))}
                                        {actions && (
                                            <td className="data-table-actions">
                                                {rowActions && <div className="data-table-actions-row">{rowActions}</div>}
                                            </td>
                                        )}
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}

            {paginator && (
                <div className="data-table-footer">
                    <p className="data-table-total">Усього: {paginator.total ?? rows.length}</p>
                    {lastPage > 1 && (
                        <nav aria-label="Сторінки" className="data-table-pager">
                            <Button disabled={page <= 1} onClick={() => go({ page: page - 1 })} size="sm">
                                Назад
                            </Button>
                            <span>
                                Сторінка {page} з {lastPage}
                            </span>
                            <Button disabled={page >= lastPage} onClick={() => go({ page: page + 1 })} size="sm">
                                Далі
                            </Button>
                        </nav>
                    )}
                </div>
            )}
        </div>
    );
}
