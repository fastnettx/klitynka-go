/**
 * Показ оцінки. Саму оцінку рахує бекенд (бали → відсоток → 1–12 за шкалою
 * викладача); тут лише назва рівня й форматування чисел для GradeBadge.
 *
 * Рівні — як у шкільній 12-бальній системі: 1–3 початковий, 4–6 середній,
 * 7–9 достатній, 10–12 високий.
 */
export const GRADE_LEVELS = [
    { id: 'initial', label: 'початковий', min: 1, max: 3 },
    { id: 'medium', label: 'середній', min: 4, max: 6 },
    { id: 'sufficient', label: 'достатній', min: 7, max: 9 },
    { id: 'high', label: 'високий', min: 10, max: 12 },
];

export function gradeLevel(grade) {
    const value = Number(grade);

    if (!Number.isInteger(value)) {
        return null;
    }

    return GRADE_LEVELS.find((level) => value >= level.min && value <= level.max) ?? null;
}

const numberFormat = new Intl.NumberFormat('uk-UA', { maximumFractionDigits: 2 });
const percentFormat = new Intl.NumberFormat('uk-UA', { maximumFractionDigits: 0 });

/** 0.75 → «0,75»; 14 → «14». Українська кома, без зайвих нулів. */
export function formatNumber(value) {
    return numberFormat.format(Number(value));
}

/** 77.8 → «78%». */
export function formatPercent(value) {
    return `${percentFormat.format(Number(value))}%`;
}
