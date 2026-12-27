import { router } from '@inertiajs/react';
import { useEffect, useRef } from 'react';

/**
 * Посилання на фото й малюнки підписані на 15 хвилин. Перечитуємо їх раніше — і коли
 * людина повертається на вкладку після довгої перерви.
 */
export const LINKS_REFRESH_MS = 10 * 60 * 1000;

/** `only` — props із посиланнями; масив має бути сталим (оголошеним поза компонентом). */
export function useLinksRefresh(only) {
    const lastLoad = useRef(0);

    useEffect(() => {
        lastLoad.current = Date.now();

        const refresh = () => {
            lastLoad.current = Date.now();
            router.reload({ only });
        };
        const refreshIfStale = () => {
            if (document.visibilityState === 'visible' && Date.now() - lastLoad.current >= LINKS_REFRESH_MS) {
                refresh();
            }
        };
        const timer = setInterval(refresh, LINKS_REFRESH_MS);
        document.addEventListener('visibilitychange', refreshIfStale);

        return () => {
            clearInterval(timer);
            document.removeEventListener('visibilitychange', refreshIfStale);
        };
    }, [only]);
}
