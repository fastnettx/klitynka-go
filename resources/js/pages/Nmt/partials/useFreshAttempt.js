import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

/** Відповіді сервера, які вже показував цей документ. */
const shown = new Set();

function keyOf(attempt) {
    return `${attempt.id}:${attempt.loaded_at}`;
}

/** Перший показ після «Назад» із чужого сайту: Inertia дістає сторінку з історії браузера. */
function restoredByBrowser() {
    return shown.size === 0 && performance.getEntriesByType?.('navigation')[0]?.type === 'back_forward';
}

/**
 * «Назад» показує спробу з історії: зі старими відповідями й часом. Відповідь, набрана
 * поверх старої відповідності, затерла б збережену, тому таку копію не показуємо, а беремо
 * свіжу. `isStale` — чекаємо на неї, `failed` — не дочекалися (немає звʼязку).
 */
export function useFreshAttempt(attempt) {
    const key = keyOf(attempt);
    const [staleKey] = useState(() => (shown.has(key) || restoredByBrowser() ? key : null));
    const [failed, setFailed] = useState(false);
    const isStale = staleKey === key;

    const refresh = () => {
        setFailed(false);
        // Вдале оновлення приносить новий loaded_at, і копія вже не застаріла.
        router.reload({ onFinish: () => setFailed(true) });
    };

    const refreshRef = useRef(refresh);
    useEffect(() => {
        shown.add(key);

        if (isStale) {
            refreshRef.current();
        }
    }, [isStale, key]);

    return { failed: isStale && failed, isStale, refresh };
}
