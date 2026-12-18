/**
 * Фільтри банку задач живуть в адресі (`?subject=geometry&tag=кути`): після F5
 * і кнопки «назад» список той самий, а посиланням на добірку можна поділитися.
 * Сервер віддає вже очищені фільтри в props `filters` — з них і будуємо адресу.
 */
export const FILTER_KEYS = ['search', 'subject', 'answer_type', 'difficulty', 'tag'];

/** Props сторінки → фільтри інтерфейсу (у полі тегу — один тег). */
export function filtersFromProps(filters = {}, currentPage = 1) {
    return {
        search: filters.search ?? '',
        subject: filters.subject ?? '',
        answer_type: filters.answer_type ?? '',
        difficulty: filters.difficulty ? String(filters.difficulty) : '',
        tag: filters.tags?.[0] ?? '',
        archived: Boolean(filters.archived),
        page: Math.max(1, Number(currentPage) || 1),
    };
}

/** Фільтри → параметри адреси: порожнє не пишемо, архів — `archived=1`, сторінку — лише після першої. */
export function filtersToParams(filters) {
    const params = new URLSearchParams();

    for (const key of FILTER_KEYS) {
        if (filters[key] !== '') {
            params.set(key, filters[key]);
        }
    }

    if (filters.archived) {
        params.set('archived', '1');
    }

    if (filters.page > 1) {
        params.set('page', String(filters.page));
    }

    return params;
}

/**
 * Нові параметри адреси після зміни одного фільтра. Будь-яка зміна, крім
 * сторінки, повертає на першу сторінку: інакше легко опинитися на порожній п'ятій.
 */
export function nextParams(params, name, value) {
    const next = new URLSearchParams(params);

    if (value === '' || value === false || value === null) {
        next.delete(name);
    } else {
        next.set(name, value === true ? '1' : String(value));
    }

    if (name !== 'page') {
        next.delete('page');
    }

    return next;
}

export function problemsUrl(params) {
    const query = params.toString();

    return query ? `/problems?${query}` : '/problems';
}

export function hasActiveFilters(filters) {
    return FILTER_KEYS.some((key) => filters[key] !== '');
}
