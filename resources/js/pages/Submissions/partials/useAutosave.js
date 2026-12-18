import { useCallback, useEffect, useRef, useState } from 'react';

/**
 * Автозбереження відповідей: зміна чекає `delay` мс тиші й тоді йде на
 * сервер. Для кожної задачі — один запит за раз; якщо поки він летів, учень
 * щось змінив, одразу йде наступний з новим значенням. Невдале збереження
 * лишається в черзі й повторюється з `retry()` або після будь-якого вдалого
 * збереження: звʼязок, мабуть, повернувся.
 *
 * Коли вкладку ховають чи закривають, усе незбережене досилається з
 * `keepalive` — так чернетка не губиться.
 *
 * `status`: `idle` (ще нічого не міняли), `saving`, `saved`, `error`.
 */
export function useAutosave(save, { delay = 700 } = {}) {
    const [status, setStatus] = useState('idle');
    const [error, setError] = useState('');
    const saveRef = useRef(save);
    const pending = useRef(new Map());
    const timers = useRef(new Map());
    const inFlight = useRef(new Map());
    const failed = useRef(false);
    // Повторний запит із колбека попереднього: через ref, бо `send` кличе сам себе.
    const sendRef = useRef(null);

    useEffect(() => {
        saveRef.current = save;
    });

    // Відповіді, що чекають у черзі без таймера й запиту, — ті, що не збереглись.
    const stranded = () =>
        [...pending.current.keys()].filter((key) => !timers.current.has(key) && !inFlight.current.has(key));

    const settle = useCallback(() => {
        if (pending.current.size === 0 && inFlight.current.size === 0 && timers.current.size === 0) {
            setStatus(failed.current ? 'error' : 'saved');
        }
    }, []);

    const send = useCallback(
        (key, options) => {
            if (inFlight.current.has(key)) {
                return inFlight.current.get(key);
            }

            if (!pending.current.has(key)) {
                return Promise.resolve();
            }

            const value = pending.current.get(key);
            pending.current.delete(key);
            setStatus('saving');

            const request = Promise.resolve()
                .then(() => saveRef.current(key, value, options))
                .then(
                    () => {
                        inFlight.current.delete(key);
                        failed.current = false;
                        setError('');

                        // Поки запит летів, учень щось змінив — шлемо новіше значення.
                        if (pending.current.has(key) && !timers.current.has(key)) {
                            return sendRef.current(key, options);
                        }

                        // Інакше інша задача, що не збереглась раніше, висіла б у черзі,
                        // а індикатор — на «Зберігаємо…».
                        const retries = stranded();

                        if (retries.length > 0) {
                            return Promise.all(retries.map((other) => sendRef.current(other, options)));
                        }

                        settle();

                        return undefined;
                    },
                    (requestError) => {
                        inFlight.current.delete(key);

                        if (!pending.current.has(key)) {
                            pending.current.set(key, value);
                        }

                        failed.current = true;
                        setError(requestError.message);
                        setStatus('error');
                    },
                );

            inFlight.current.set(key, request);

            return request;
        },
        [settle],
    );

    useEffect(() => {
        sendRef.current = send;
    }, [send]);

    const change = useCallback(
        (key, value, wait = delay) => {
            pending.current.set(key, value);
            clearTimeout(timers.current.get(key));
            setStatus('saving');

            timers.current.set(
                key,
                setTimeout(() => {
                    timers.current.delete(key);
                    send(key);
                }, wait),
            );
        },
        [delay, send],
    );

    /** Надіслати все незбережене зараз. `true` — усе збережено. */
    const flush = useCallback(
        async (options) => {
            for (const [key, timer] of timers.current) {
                clearTimeout(timer);
                timers.current.delete(key);
            }

            failed.current = false;

            while (pending.current.size > 0 || inFlight.current.size > 0) {
                const keys = new Set([...pending.current.keys(), ...inFlight.current.keys()]);
                await Promise.all([...keys].map((key) => send(key, options)));

                if (failed.current) {
                    return false;
                }
            }

            settle();

            return true;
        },
        [send, settle],
    );

    useEffect(() => {
        const flushOnLeave = () => {
            if (document.visibilityState === 'hidden') {
                flush({ keepalive: true });
            }
        };
        const flushOnHide = () => flush({ keepalive: true });

        document.addEventListener('visibilitychange', flushOnLeave);
        window.addEventListener('pagehide', flushOnHide);

        return () => {
            document.removeEventListener('visibilitychange', flushOnLeave);
            window.removeEventListener('pagehide', flushOnHide);
            // Перехід на іншу сторінку застосунку — теж не губимо набране.
            flush({ keepalive: true });
        };
    }, [flush]);

    return { change, error, flush, retry: flush, status };
}
