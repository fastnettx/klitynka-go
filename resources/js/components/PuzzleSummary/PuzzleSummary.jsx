import { Icon } from '../Icon/Icon';
import { plural } from '../../utils/plural';
import './PuzzleSummary.css';

/**
 * Короткий підсумок «Цікавих задач»: зірки, скільки розвʼязано й отримані відзнаки.
 * Для профілю учня й кабінету батьків; `summary` — `{ stars, solved, badges }` із сервера.
 */
export function PuzzleSummary({ summary }) {
    const earned = (summary.badges ?? []).filter((badge) => badge.awarded_at);

    return (
        <div className="puzzle-summary-line">
            <p>
                <Icon name="star" size={18} />
                <strong>{plural(summary.stars, 'зірка', 'зірки', 'зірок')},</strong>
                <span>розвʼязано {plural(summary.solved, 'головоломку', 'головоломки', 'головоломок')}</span>
            </p>
            {earned.length > 0 ? (
                <ul aria-label="Відзнаки">
                    {earned.map((badge) => (
                        <li key={badge.key} title={badge.description}>
                            <Icon name="trophy" size={16} />
                            {badge.title}
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="field-hint">Відзнак поки немає.</p>
            )}
        </div>
    );
}
