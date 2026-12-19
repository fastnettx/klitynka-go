import { Badge } from '@/components/Badge/Badge';
import { Icon } from '@/components/Icon/Icon';

/** Кольори Filament (`warning`, `success`, `info`…) → тон `Badge`. */
const TONES = {
    primary: 'accent',
    info: 'accent',
    success: 'success',
    warning: 'warning',
    danger: 'danger',
    gray: 'neutral',
};

export function toneOf(color) {
    return TONES[color] ?? 'neutral';
}

/** Так/ні в таблиці: іконка й слово, а не лише колір. */
export function YesNo({ value }) {
    return value ? (
        <Badge tone="success">
            <Icon name="check" size={12} /> Так
        </Badge>
    ) : (
        <Badge>
            <Icon name="close" size={12} /> Ні
        </Badge>
    );
}

/** Підпис значення з переліку `[{ value, label }]`; невідоме показується як є. */
export function optionLabel(options = [], value) {
    return options.find((option) => String(option.value) === String(value))?.label ?? value;
}

/** Фільтр «так / ні» (`1` / `0`), як TernaryFilter у Filament. */
export const YES_NO_OPTIONS = [
    { value: '1', label: 'Так' },
    { value: '0', label: 'Ні' },
];

/** Порожнє значення в клітинці. */
export const DASH = '—';
