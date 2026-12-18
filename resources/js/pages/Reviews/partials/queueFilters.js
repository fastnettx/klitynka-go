import { QUEUE_FILTERS } from '@/constants/review';

/**
 * Фільтри черги перевірки (`group`, `student`, `assignment`) — в адресі: черга
 * й екран перевірки передають їх одне одному, щоб «Наступна» й «До черги» йшли
 * тією самою вибіркою. Сервер віддає вже очищені фільтри в props `filters`.
 */

/** `{ group: '1', student: null }` → `?group=1` (порожні не пишемо). */
export function filtersQuery(filters = {}) {
    const params = new URLSearchParams();

    for (const key of QUEUE_FILTERS) {
        const value = filters[key];

        if (value !== undefined && value !== null && value !== '') {
            params.set(key, String(value));
        }
    }

    const query = params.toString();

    return query ? `?${query}` : '';
}

/** Фільтри з адреси сторінки (`usePage().url`). */
export function filtersFromUrl(url) {
    const params = new URL(url, 'http://localhost').searchParams;

    return Object.fromEntries(QUEUE_FILTERS.filter((key) => params.get(key)).map((key) => [key, params.get(key)]));
}

/** Параметр адреси сторінки (`view`). */
export function urlParam(url, name) {
    return new URL(url, 'http://localhost').searchParams.get(name);
}
