// Після деплою старі файли збірки зникають із сервера, а відкрита вкладка ще
// просить їх за старими іменами. Лікується одним перезавантаженням сторінки —
// але лише одним: якщо файл не вантажиться й після нього, далі показуємо помилку,
// а не крутимо сторінку по колу.

const RELOAD_KEY = 'klitynka:chunk-reload-at';
const RELOAD_GUARD_MS = 30_000;

const CHUNK_ERROR_PATTERNS = [
    'Failed to fetch dynamically imported module',
    'error loading dynamically imported module',
    'Importing a module script failed',
    'Unable to preload CSS',
];

export function isChunkLoadError(error) {
    const message = String(error?.message ?? error ?? '');

    return error?.name === 'ChunkLoadError' || CHUNK_ERROR_PATTERNS.some((pattern) => message.includes(pattern));
}

/** Перезавантажує сторінку, якщо цього не робили щойно. Повертає, чи перезавантажує. */
export function reloadOnceForNewVersion({ now = Date.now(), storage, reload = () => window.location.reload() } = {}) {
    let store;
    let last;

    // Навіть звертання до `window.sessionStorage` кидає SecurityError, якщо
    // cookies заблоковані, — тому і воно всередині try.
    try {
        store = storage ?? window.sessionStorage;
        last = Number(store.getItem(RELOAD_KEY)) || 0;
    } catch {
        // Приватний режим без sessionStorage — тоді просто не перезавантажуємо.
        return false;
    }

    if (now - last < RELOAD_GUARD_MS) {
        return false;
    }

    try {
        store.setItem(RELOAD_KEY, String(now));
    } catch {
        return false;
    }

    reload();

    return true;
}
