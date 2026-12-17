/** Кольори груп — ті самі значення, що й `GroupColor` на бекенді. */
export const GROUP_COLORS = [
    { value: 'blue', label: 'Синій' },
    { value: 'green', label: 'Зелений' },
    { value: 'amber', label: 'Бурштиновий' },
    { value: 'red', label: 'Червоний' },
    { value: 'purple', label: 'Фіолетовий' },
    { value: 'teal', label: 'Бірюзовий' },
    { value: 'pink', label: 'Рожевий' },
    { value: 'slate', label: 'Сірий' },
];

/** CSS-колір групи з токенів; невідомий колір — сірий. */
export function groupColor(color) {
    return GROUP_COLORS.some((item) => item.value === color) ? `var(--group-${color})` : 'var(--group-slate)';
}

/** «8-А» для учня в групі, «Індивідуально» — без групи. */
export function groupLabel(group) {
    return group ? group.name : 'Індивідуально';
}
