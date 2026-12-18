import { router, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { boardColumns, loadBoardOrder, moveWithinColumn, saveBoardOrder } from '@/utils/boardOrdering';
import { filtersQuery, urlParam } from './partials/queueFilters';
import { QueueView } from './partials/QueueView';
import './Reviews.css';

const NO_OPTIONS = { groups: [], students: [], assignments: [], has_individuals: false };

const byName = (first, second) => (first.name ?? first.title).localeCompare(second.name ?? second.title, 'uk');

/** Варіанти фільтрів сервер рахує з усієї черги (щоб не зникали, коли фільтр уже обрано); сортуємо тут. */
function sortedOptions(options = NO_OPTIONS) {
    return {
        assignments: [...(options.assignments ?? [])].sort(byName),
        groups: [...(options.groups ?? [])].sort(byName),
        hasIndividuals: Boolean(options.has_individuals),
        students: [...(options.students ?? [])].sort(byName),
    };
}

const asField = (value) => (value === null || value === undefined ? '' : String(value));

/**
 * Черга перевірки курсу. Фільтри — в адресі (`?group=&student=&assignment=`),
 * чергу вже відфільтровану віддає сервер. Вигляд (дошка чи список, `?view=list`)
 * і власний порядок карток у колонках — лише в браузері (localStorage).
 */
export default function Queue({ course, filters = {}, options, queue = [] }) {
    const page = usePage();
    const userId = page.props.auth?.user?.id;
    const fields = {
        group: asField(filters.group),
        student: asField(filters.student),
        assignment: asField(filters.assignment),
    };
    const query = filtersQuery(fields);
    const hasFilters = query !== '';
    const [view, setView] = useState(() => (urlParam(page.url, 'view') === 'list' ? 'list' : 'board'));
    const [order, setOrder] = useState(() => loadBoardOrder(userId, course.id));

    const columns = useMemo(() => boardColumns(queue, order), [queue, order]);
    const sorted = useMemo(() => sortedOptions(options), [options]);
    const base = `/courses/${course.id}/review`;

    const go = (nextFields, nextView = view) => {
        const params = new URLSearchParams(filtersQuery(nextFields).slice(1));

        if (nextView === 'list') {
            params.set('view', 'list');
        }

        const search = params.toString();

        return `${base}${search ? `?${search}` : ''}`;
    };

    const changeFilters = (change) => {
        router.get(go({ ...fields, ...change }), {}, { preserveScroll: true, preserveState: true, replace: true });
    };

    // Вигляд — лише в адресі браузера: сервер на нього не зважає, тож без запиту.
    const changeView = (value) => {
        const next = value === 'list' ? 'list' : 'board';

        setView(next);
        router.replace({ url: go(fields, next), preserveScroll: true, preserveState: true });
    };

    const reorder = (activeId, overId) => {
        const move = moveWithinColumn(columns, activeId, overId);

        if (!move) {
            return;
        }

        // Порядок фільтрованої колонки вливаємо в повний: картки, яких зараз не
        // видно, лишаються на своїх місцях після видимих.
        const visible = new Set(move.ids);
        const rest = (order[move.column] ?? []).filter((id) => !visible.has(id));
        const next = { ...order, [move.column]: [...move.ids, ...rest] };

        setOrder(next);
        saveBoardOrder(userId, course.id, next);
    };

    return (
        <AppLayout title="Перевірка робіт">
            <div className="review-queue-page">
                <PageHeader
                    back={{ label: 'До курсу', to: `/courses/${course.id}` }}
                    eyebrow={course.title}
                    title="Перевірка робіт"
                />
                <QueueView
                    columns={columns}
                    filters={fields}
                    hasFilters={hasFilters}
                    linkTo={(card) => `/review/${card.id}${query}`}
                    onChangeFilter={(key, value) => changeFilters({ [key]: value })}
                    onChangeView={changeView}
                    onClearFilters={() => changeFilters({ group: '', student: '', assignment: '' })}
                    onReorder={reorder}
                    options={sorted}
                    view={view}
                />
            </div>
        </AppLayout>
    );
}
