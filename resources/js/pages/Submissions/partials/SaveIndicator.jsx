import { Button } from '@/components/Button/Button';
import './SaveIndicator.css';

const SAVE_STATUS = {
    idle: 'Відповіді зберігаються самі',
    saving: 'Зберігаємо…',
    saved: 'Усе збережено',
};

/** Стан автозбереження: `autosave` — з `useAutosave`. */
export function SaveIndicator({ error, onRetry, status }) {
    if (status === 'error') {
        return (
            <p className="save-indicator is-error" role="status">
                Не збережено. {error}{' '}
                <Button onClick={onRetry} size="sm" variant="ghost">
                    Повторити
                </Button>
            </p>
        );
    }

    return (
        <p className={`save-indicator is-${status}`} role="status">
            {SAVE_STATUS[status]}
        </p>
    );
}
