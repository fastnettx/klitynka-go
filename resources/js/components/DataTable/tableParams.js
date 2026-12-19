/**
 * Стан таблиці адмінки живе в адресі (`?search=…&role=teacher&sort=name&direction=asc&page=2`):
 * після F5 і кнопки «назад» список той самий, посиланням можна поділитися.
 * Тут — чиста логіка: як з адреси й дії людини отримати нові параметри.
 */

/** `/admin/users?role=teacher` → `/admin/users`. */
export function pathFromUrl(url = '') {
    return url.split(/[?#]/)[0] || '/';
}

/** Параметри з адреси сторінки. */
export function paramsFromUrl(url = '') {
    const query = url.split('#')[0].split('?')[1] ?? '';

    return new URLSearchParams(query);
}

/**
 * Нові параметри після зміни одного: порожнє значення прибирає параметр. Будь-яка
 * зміна, крім сторінки, повертає на першу — інакше легко опинитися на порожній п'ятій.
 */
export function withParams(params, changes) {
    const next = new URLSearchParams(params);

    for (const [name, value] of Object.entries(changes)) {
        if (value === '' || value === null || value === undefined) {
            next.delete(name);
        } else {
            next.set(name, String(value));
        }
    }

    if (!('page' in changes)) {
        next.delete('page');
    }

    if (next.get('page') === '1') {
        next.delete('page');
    }

    return next;
}

/** Клік по заголовку: та сама колонка — інший напрямок, нова — за зростанням. */
export function nextSort(sort, column) {
    if (sort?.column === column) {
        return { column, direction: sort.direction === 'asc' ? 'desc' : 'asc' };
    }

    return { column, direction: 'asc' };
}

/** Чи звужено список пошуком або фільтром (для порожнього стану «нічого не знайдено»). */
export function hasActiveFilters(params, names) {
    return names.some((name) => (params.get(name) ?? '') !== '');
}
