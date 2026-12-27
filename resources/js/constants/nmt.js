/** Види тестів НМТ — як `models.NmtTestKind`. */
export const TEST_KINDS = { full: 'Повний тест', topic: 'За темою' };

/** Розділи тем — як `models.NmtSection`. */
export const NMT_SECTIONS = { algebra: 'Алгебра', geometry: 'Геометрія' };

/** Предмети НМТ на вибір — ключі `models.NmtElectives`. */
export const NMT_ELECTIVES = {
    foreign: 'Іноземна мова',
    biology: 'Біологія',
    physics: 'Фізика',
    chemistry: 'Хімія',
    literature: 'Українська література',
    geography: 'Географія',
};

/** Межі — як у валідації бекенду. */
export const NMT_LIMITS = { problems: 50, points: 20, duration: 300, minYear: 2016, maxYear: 2100 };

/** Обʼєкт «значення → підпис» → варіанти для `Select`. */
export function toOptions(labels) {
    return Object.entries(labels).map(([value, label]) => ({ value, label }));
}
