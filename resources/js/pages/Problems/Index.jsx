import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { Input } from '@/components/Input/Input';
import { MathText } from '@/components/MathText/MathText';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { Skeleton, SkeletonGroup } from '@/components/Skeleton/Skeleton';
import { Tabs } from '@/components/Tabs/Tabs';
import { useToast } from '@/components/Toast/toastContext';
import { ANSWER_TYPES, DIFFICULTIES, problemName } from '@/constants/problems';
import { SUBJECTS } from '@/constants/subjects';
import { FALLBACK_MESSAGE } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { firstError, visit } from '@/utils/inertiaVisit';
import { plural } from '@/utils/plural';
import { ProblemBadges } from './partials/ProblemBadges';
import {
    filtersFromProps,
    filtersToParams,
    hasActiveFilters,
    nextParams,
    problemsUrl,
} from './partials/problemFilters';
import { ProblemPreviewDialog } from './partials/ProblemPreviewDialog';
import './Problems.css';

const SEARCH_DELAY_MS = 300;

const SCOPES = [
    { id: 'active', label: 'Активні' },
    { id: 'archived', label: 'Архів' },
];

const SUBJECT_OPTIONS = [
    { value: '', label: 'Усі предмети' },
    ...SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label })),
];
const TYPE_OPTIONS = [{ value: '', label: 'Усі типи' }, ...ANSWER_TYPES.map(({ label, value }) => ({ label, value }))];
const DIFFICULTY_OPTIONS = [
    { value: '', label: 'Будь-яка' },
    ...DIFFICULTIES.map((item) => ({ value: String(item.value), label: item.label })),
];

/** Фільтри змінюють адресу; сервер віддає новий список, а стан сторінки (поле пошуку, фокус) лишається. */
function go(params, { replace = false } = {}) {
    router.get(problemsUrl(params), {}, { preserveScroll: true, preserveState: true, replace });
}

/**
 * Банк задач викладача: власні задачі з фільтрами, перегляд, дублювання й
 * архів. Видалити можна лише задачу з архіву. Список, фільтри й теги — з props.
 */
export default function Index({ filters: rawFilters, problems, tags = [] }) {
    const toast = useToast();
    const filters = filtersFromProps(rawFilters, problems?.current_page);
    const query = filtersToParams(filters).toString();
    const list = problems?.data ?? [];

    // Остання задача на останній сторінці пішла в архів — сторінки більше
    // немає. Повертаємось на останню наявну, а не показуємо «порожній банк».
    const lastPage = Math.max(1, problems?.last_page ?? 1);
    const isPastLastPage = filters.page > lastPage;

    useEffect(() => {
        if (isPastLastPage) {
            go(nextParams(new URLSearchParams(query), 'page', lastPage > 1 ? lastPage : ''), { replace: true });
        }
    }, [isPastLastPage, lastPage, query]);

    // Чернетка пошуку дійсна, поки пошук в адресі — той, від якого її почали,
    // або той, що вже надіслано й чекає відповіді. Інакше адреса змінилася
    // по-іншому (кнопка «назад», скидання фільтрів) і поле показує адресу.
    const [draft, setDraft] = useState({ base: filters.search, sent: null, value: filters.search });
    const isDrafting = draft.base === filters.search || draft.sent === filters.search;
    const search = isDrafting ? draft.value : filters.search;

    // Пошук іде в адресу не на кожну літеру, а коли людина зупинилася.
    useEffect(() => {
        const value = draft.value.trim();

        if (!isDrafting || value === filters.search || value === draft.sent) {
            return undefined;
        }

        const timer = setTimeout(() => {
            setDraft((current) => ({ ...current, base: filters.search, sent: value }));
            go(nextParams(new URLSearchParams(query), 'search', value), { replace: true });
        }, SEARCH_DELAY_MS);

        return () => clearTimeout(timer);
    }, [draft, isDrafting, filters.search, query]);

    const changeSearch = (value) =>
        setDraft((current) => (isDrafting ? { ...current, value } : { base: filters.search, sent: null, value }));

    const [previewed, setPreviewed] = useState(null);
    const [toDelete, setToDelete] = useState(null);
    // Місце в списку, куди повернути фокус, коли картка зникла (архів,
    // повернення, видалення). Інакше фокус падає на body і людина з клавіатури
    // починає зі шапки сторінки.
    const [focusSlot, setFocusSlot] = useState(null);
    const panelRef = useRef(null);

    // Фокус переносимо, коли сервер уже віддав список без цієї задачі: на
    // сусідню на тому ж місці (або на останню), а в порожньому списку — на панель.
    useEffect(() => {
        if (!focusSlot || isPastLastPage || list.some((problem) => problem.id === focusSlot.goneId)) {
            return;
        }

        const openers = panelRef.current?.querySelectorAll('.problem-item-open') ?? [];
        const target = openers[Math.min(focusSlot.slot, openers.length - 1)] ?? panelRef.current;

        target?.focus();
        setFocusSlot(null);
    }, [focusSlot, isPastLastPage, list]);

    const gone = (problem) => ({
        goneId: problem.id,
        slot: Math.max(
            0,
            list.findIndex((item) => item.id === problem.id),
        ),
    });

    const setFilter = (name, value) => go(nextParams(new URLSearchParams(query), name, value));

    const handleResetFilters = () => go(new URLSearchParams(filters.archived ? 'archived=1' : ''));

    const showError = (errors) => toast.error(firstError(errors) || FALLBACK_MESSAGE);

    // Копію сервер одразу відкриває в редакторі, тост приходить флешем.
    const handleDuplicate = (problem) => router.post(`/problems/${problem.id}/copies`, {}, { onError: showError });

    const handleArchive = (problem) => {
        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setPreviewed(null);
                setFocusSlot(gone(problem));
            },
            onError: showError,
        };

        if (problem.is_archived) {
            router.delete(`/problems/${problem.id}/archive`, options);
        } else {
            router.post(`/problems/${problem.id}/archive`, {}, options);
        }
    };

    const handleDelete = () =>
        visit('delete', `/problems/${toDelete.id}`).then(() => {
            setFocusSlot(gone(toDelete));
            setToDelete(null);
            setPreviewed(null);
        });

    return (
        <AppLayout title="Банк задач">
            <div className="problems-page">
                <PageHeader
                    actions={
                        <Button icon="plus" to="/problems/create" variant="primary">
                            Нова задача
                        </Button>
                    }
                    description="Ваші задачі з формулами. Їх бачите лише ви; з них збиратимете завдання для учнів."
                    eyebrow="Задачі"
                    title="Банк задач"
                />

                <Tabs
                    label="Які задачі показати"
                    onChange={(scope) => setFilter('archived', scope === 'archived')}
                    tabs={SCOPES}
                    value={filters.archived ? 'archived' : 'active'}
                >
                    <div className="problems-panel" ref={panelRef} tabIndex={-1}>
                        <Filters
                            filters={filters}
                            onChangeFilter={setFilter}
                            onChangeSearch={changeSearch}
                            search={search}
                            tags={tags}
                        />

                        {isPastLastPage ? (
                            <SkeletonGroup label="Завантажуємо задачі…">
                                <ul className="problem-list">
                                    {[1, 2, 3].map((key) => (
                                        <Card as="li" key={key}>
                                            <Skeleton width="40%" />
                                            <Skeleton lines={2} />
                                        </Card>
                                    ))}
                                </ul>
                            </SkeletonGroup>
                        ) : (
                            <ProblemList
                                filters={filters}
                                list={list}
                                onArchive={handleArchive}
                                onChangePage={(page) => setFilter('page', page)}
                                onDelete={setToDelete}
                                onDuplicate={handleDuplicate}
                                onPreview={setPreviewed}
                                onResetFilters={handleResetFilters}
                                problems={problems}
                            />
                        )}
                    </div>
                </Tabs>

                {previewed && (
                    <ProblemPreviewDialog
                        onArchive={handleArchive}
                        onClose={() => setPreviewed(null)}
                        onDuplicate={handleDuplicate}
                        problem={previewed}
                    />
                )}

                {toDelete && (
                    <ConfirmDialog
                        confirmLabel="Видалити задачу"
                        onCancel={() => setToDelete(null)}
                        onConfirm={handleDelete}
                        title={`Видалити «${problemName(toDelete)}»?`}
                    >
                        Задача й її малюнки зникнуть назавжди. Скасувати це не можна.
                    </ConfirmDialog>
                )}
            </div>
        </AppLayout>
    );
}

function ProblemList({
    filters,
    list,
    onArchive,
    onChangePage,
    onDelete,
    onDuplicate,
    onPreview,
    onResetFilters,
    problems,
}) {
    if (list.length === 0) {
        if (hasActiveFilters(filters)) {
            return (
                <EmptyState
                    action={
                        <Button onClick={onResetFilters} variant="primary">
                            Скинути фільтри
                        </Button>
                    }
                    title="Нічого не знайдено"
                >
                    Спробуйте інше слово або приберіть частину фільтрів.
                </EmptyState>
            );
        }

        if (filters.archived) {
            return (
                <EmptyState title="В архіві порожньо">
                    Сюди потрапляють задачі, які вам поки не потрібні. Звідси їх можна повернути або видалити назавжди.
                </EmptyState>
            );
        }

        return (
            <EmptyState
                action={
                    <Button icon="plus" to="/problems/create" variant="primary">
                        Створити задачу
                    </Button>
                }
                title="Почніть з першої задачі"
            >
                Напишіть умову з формулами, вкажіть правильну відповідь — і задача чекатиме тут, поки не знадобиться.
            </EmptyState>
        );
    }

    return (
        <>
            <p className="problem-count" role="status">
                {plural(problems?.total ?? list.length, 'задача', 'задачі', 'задач')}
            </p>
            <ul className="problem-list">
                {list.map((problem) => (
                    <ProblemItem
                        key={problem.id}
                        onArchive={onArchive}
                        onDelete={onDelete}
                        onDuplicate={onDuplicate}
                        onPreview={onPreview}
                        problem={problem}
                    />
                ))}
            </ul>

            {problems.last_page > 1 && (
                <nav aria-label="Сторінки" className="pager">
                    <Button
                        disabled={problems.current_page <= 1}
                        onClick={() => onChangePage(problems.current_page - 1)}
                    >
                        Назад
                    </Button>
                    <span>
                        Сторінка {problems.current_page} з {problems.last_page}
                    </span>
                    <Button
                        disabled={problems.current_page >= problems.last_page}
                        onClick={() => onChangePage(problems.current_page + 1)}
                    >
                        Далі
                    </Button>
                </nav>
            )}
        </>
    );
}

function ProblemItem({ onArchive, onDelete, onDuplicate, onPreview, problem }) {
    const name = problemName(problem);

    return (
        <Card as="li" className="problem-item">
            <div className="problem-item-head">
                <h2 className="problem-item-title">
                    <button className="problem-item-open" onClick={() => onPreview(problem)} type="button">
                        {name}
                    </button>
                </h2>
                <ProblemBadges problem={problem} />
            </div>

            <MathText className="problem-item-statement">{problem.statement}</MathText>

            {problem.tags.length > 0 && (
                <ul aria-label="Теги" className="problem-item-tags">
                    {problem.tags.map((tag) => (
                        <li key={tag}>#{tag}</li>
                    ))}
                </ul>
            )}

            <div className="problem-item-actions">
                {problem.is_archived ? (
                    <>
                        <Button
                            aria-label={`Повернути з архіву «${name}»`}
                            icon="refresh"
                            onClick={() => onArchive(problem)}
                            size="sm"
                        >
                            Повернути
                        </Button>
                        <Button
                            aria-label={`Видалити «${name}»`}
                            icon="trash"
                            onClick={() => onDelete(problem)}
                            size="sm"
                            variant="ghost"
                        >
                            Видалити
                        </Button>
                    </>
                ) : (
                    <>
                        <Button aria-label={`Змінити «${name}»`} icon="pencil" size="sm" to={`/problems/${problem.id}`}>
                            Змінити
                        </Button>
                        <Button
                            aria-label={`Дублювати «${name}»`}
                            icon="copy"
                            onClick={() => onDuplicate(problem)}
                            size="sm"
                            variant="ghost"
                        >
                            Дублювати
                        </Button>
                        <Button
                            aria-label={`В архів «${name}»`}
                            icon="archive"
                            onClick={() => onArchive(problem)}
                            size="sm"
                            variant="ghost"
                        >
                            В архів
                        </Button>
                    </>
                )}
            </div>
        </Card>
    );
}

function Filters({ filters, onChangeFilter, onChangeSearch, search, tags }) {
    const tagOptions = [{ value: '', label: 'Усі теги' }, ...tags.map((tag) => ({ value: tag, label: tag }))];

    // Тег з адреси, якого вже немає в банку, все одно показуємо — інакше фільтр
    // діяв би непомітно.
    if (filters.tag && !tags.includes(filters.tag)) {
        tagOptions.push({ value: filters.tag, label: filters.tag });
    }

    return (
        <div className="problem-filters" role="search">
            <Input
                autoComplete="off"
                hideLabel
                label="Пошук у назві й умові"
                onChange={(event) => onChangeSearch(event.target.value)}
                placeholder="Пошук у назві й умові"
                type="search"
                value={search}
            />
            <Select
                hideLabel
                label="Предмет"
                onChange={(event) => onChangeFilter('subject', event.target.value)}
                options={SUBJECT_OPTIONS}
                value={filters.subject}
            />
            <Select
                hideLabel
                label="Тип відповіді"
                onChange={(event) => onChangeFilter('answer_type', event.target.value)}
                options={TYPE_OPTIONS}
                value={filters.answer_type}
            />
            <Select
                hideLabel
                label="Складність"
                onChange={(event) => onChangeFilter('difficulty', event.target.value)}
                options={DIFFICULTY_OPTIONS}
                value={filters.difficulty}
            />
            <Select
                hideLabel
                label="Тег"
                onChange={(event) => onChangeFilter('tag', event.target.value)}
                options={tagOptions}
                value={filters.tag}
            />
        </div>
    );
}
