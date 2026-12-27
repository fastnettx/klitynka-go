/** Швидкі коментарі на екрані перевірки — вставляються одним кліком. */
export const COMMENT_TEMPLATES = [
    'Правильно, молодець!',
    'Перевірте обчислення.',
    'Помилка в знаку.',
    'Не вистачає пояснення ходу розвʼязку.',
    'Запишіть відповідь повністю.',
    'Перевірте одиниці виміру.',
];

/** Результат автоперевірки для викладача. */
export const AUTO_RESULTS = {
    correct: { label: 'Автоперевірка: правильно', tone: 'success' },
    incorrect: { label: 'Автоперевірка: неправильно', tone: 'danger' },
    partial: { label: 'Автоперевірка: частково правильно', tone: 'warning' },
    needs_review: { label: 'Чекає вашої перевірки', tone: 'warning' },
};

/** Фільтри черги, що передаються між чергою й екраном перевірки. */
export const QUEUE_FILTERS = ['group', 'student', 'assignment'];

export function queueFilters(searchParams) {
    return Object.fromEntries(
        QUEUE_FILTERS.filter((key) => searchParams.get(key)).map((key) => [key, searchParams.get(key)]),
    );
}

export function filtersQuery(filters) {
    const query = new URLSearchParams(filters).toString();

    return query ? `?${query}` : '';
}
