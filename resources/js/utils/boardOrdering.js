import { arrayMove } from '@dnd-kit/sortable';

/**
 * Власний порядок карток у колонках черги перевірки. Картки перетягуються
 * лише в межах колонки (рішення замовника, розділ 8), а порядок — особиста
 * черга викладача, тому живе в браузері (`localStorage`), а не на сервері.
 *
 * Порядок — `{ [колонка]: [id, …] }`. Нові картки, яких у ньому ще немає,
 * стають у кінець у порядку сервера; зниклі просто пропускаються.
 */

export const REVIEW_COLUMNS = ['submitted', 'returned', 'graded'];

/** Картки колонки у збереженому порядку. */
export function orderColumn(cards, savedIds = []) {
    const byId = new Map(cards.map((card) => [card.id, card]));
    const known = savedIds.filter((id) => byId.has(id)).map((id) => byId.get(id));
    const placed = new Set(known.map((card) => card.id));

    return [...known, ...cards.filter((card) => !placed.has(card.id))];
}

/** `{ submitted: [...], returned: [...], graded: [...] }` у збереженому порядку. */
export function boardColumns(cards, order = {}) {
    return Object.fromEntries(
        REVIEW_COLUMNS.map((column) => [
            column,
            orderColumn(
                cards.filter((card) => card.status === column),
                order[column],
            ),
        ]),
    );
}

/**
 * Новий порядок після перетягування `activeId` на місце `overId`. Картки з
 * різних колонок не міняються місцями — порядок лишається як був.
 */
export function moveWithinColumn(columns, activeId, overId) {
    const column = REVIEW_COLUMNS.find((name) => columns[name].some((card) => card.id === activeId));

    if (!column || activeId === overId) {
        return null;
    }

    const ids = columns[column].map((card) => card.id);
    const to = ids.indexOf(overId);

    if (to === -1) {
        return null;
    }

    return { column, ids: arrayMove(ids, ids.indexOf(activeId), to) };
}

/**
 * Наступна здача, що чекає перевірки, після `currentId` — у порядку черги.
 * Якщо поточної в колонці «Здано» вже немає (її щойно оцінили), — перша, що
 * лишилась.
 */
export function nextToReview(columns, currentId) {
    const waiting = columns.submitted.filter((card) => card.id !== currentId);
    const index = columns.submitted.findIndex((card) => card.id === currentId);

    if (index === -1) {
        return waiting[0] ?? null;
    }

    return columns.submitted.slice(index + 1)[0] ?? waiting[0] ?? null;
}

const storageKey = (userId, courseId) => `klitynka:review-order:${userId}:${courseId}`;

export function loadBoardOrder(userId, courseId) {
    try {
        const saved = JSON.parse(window.localStorage.getItem(storageKey(userId, courseId)) ?? '{}');

        return saved && typeof saved === 'object' ? saved : {};
    } catch {
        return {};
    }
}

export function saveBoardOrder(userId, courseId, order) {
    try {
        window.localStorage.setItem(storageKey(userId, courseId), JSON.stringify(order));
    } catch {
        // Приватний режим чи переповнене сховище — порядок просто не запамʼятається.
    }
}
