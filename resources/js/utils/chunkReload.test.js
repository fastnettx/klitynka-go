import { describe, expect, it, vi } from 'vite-plus/test';
import { isChunkLoadError, reloadOnceForNewVersion } from './chunkReload';

function memoryStorage() {
    const values = new Map();

    return {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
    };
}

describe('isChunkLoadError', () => {
    it('recognises missing chunks in every browser', () => {
        expect(isChunkLoadError(new TypeError('Failed to fetch dynamically imported module: /assets/a.js'))).toBe(true);
        expect(isChunkLoadError(new TypeError('error loading dynamically imported module'))).toBe(true);
        expect(isChunkLoadError(new TypeError('Importing a module script failed.'))).toBe(true);
        expect(isChunkLoadError({ name: 'ChunkLoadError', message: '' })).toBe(true);
    });

    it('ignores ordinary errors', () => {
        expect(isChunkLoadError(new Error('Cannot read properties of undefined'))).toBe(false);
        expect(isChunkLoadError(null)).toBe(false);
    });
});

describe('reloadOnceForNewVersion', () => {
    it('reloads once and not again right after', () => {
        const storage = memoryStorage();
        const reload = vi.fn();

        expect(reloadOnceForNewVersion({ now: 1_000_000, storage, reload })).toBe(true);
        expect(reloadOnceForNewVersion({ now: 1_005_000, storage, reload })).toBe(false);
        expect(reload).toHaveBeenCalledTimes(1);
    });

    it('reloads again after the guard window', () => {
        const storage = memoryStorage();
        const reload = vi.fn();

        reloadOnceForNewVersion({ now: 1_000_000, storage, reload });
        expect(reloadOnceForNewVersion({ now: 1_100_000, storage, reload })).toBe(true);
        expect(reload).toHaveBeenCalledTimes(2);
    });

    it('does nothing without session storage', () => {
        const reload = vi.fn();
        const storage = {
            getItem: () => {
                throw new Error('denied');
            },
        };

        expect(reloadOnceForNewVersion({ storage, reload })).toBe(false);
        expect(reload).not.toHaveBeenCalled();
    });

    it('does nothing when the browser refuses access to session storage', () => {
        const reload = vi.fn();
        vi.stubGlobal('window', {
            get sessionStorage() {
                throw new Error('SecurityError');
            },
        });

        expect(reloadOnceForNewVersion({ reload })).toBe(false);
        expect(reload).not.toHaveBeenCalled();
        vi.unstubAllGlobals();
    });
});
