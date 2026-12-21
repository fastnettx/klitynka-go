import { plural } from '@/utils/plural';

const MAX_STARS = 3;

export const starsText = (count) => plural(count, 'зірка', 'зірки', 'зірок');

/** Складність головоломки зірками; зміст дублює текст для читача екрана. */
export function Stars({ count, label = 'Складність' }) {
    return (
        <span className="puzzle-stars">
            <span aria-hidden="true">
                {'★'.repeat(count)}
                <span className="puzzle-stars-empty">{'★'.repeat(Math.max(MAX_STARS - count, 0))}</span>
            </span>
            <span className="visually-hidden">
                {label}: {count} із {MAX_STARS}
            </span>
        </span>
    );
}
