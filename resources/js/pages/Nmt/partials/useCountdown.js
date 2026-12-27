import { useEffect, useRef, useState } from 'react';

/**
 * Скільки секунд лишилось; `null` — без таймера. Рахує від моменту завантаження, тож
 * годинник пристрою може відставати, а сплячий телефон часу не «заощаджує».
 * `onExpire` викликається один раз, коли час вийшов.
 */
export function useCountdown(secondsLeft, onExpire) {
    const [left, setLeft] = useState(secondsLeft);
    const expireRef = useRef(onExpire);

    useEffect(() => {
        expireRef.current = onExpire;
    });

    useEffect(() => {
        if (secondsLeft === null) {
            return undefined;
        }

        const endsAt = Date.now() + secondsLeft * 1000;
        let timer = null;
        const tick = () => {
            const next = Math.max(0, Math.ceil((endsAt - Date.now()) / 1000));
            setLeft(next);

            if (next === 0) {
                clearInterval(timer);
                document.removeEventListener('visibilitychange', tick);
                expireRef.current();
            }
        };

        timer = setInterval(tick, 1000);
        document.addEventListener('visibilitychange', tick);

        return () => {
            clearInterval(timer);
            document.removeEventListener('visibilitychange', tick);
        };
    }, [secondsLeft]);

    return left;
}
