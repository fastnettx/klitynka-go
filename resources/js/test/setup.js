import { afterEach } from 'vite-plus/test';

// Testing Library прибирає відрендерене після кожного тесту лише тоді, коли
// бачить глобальний afterEach. У нас globals вимкнені, тому — вручну, і лише
// там, де є DOM.
afterEach(async () => {
    if (typeof document === 'undefined') {
        return;
    }

    const { cleanup } = await import('@testing-library/react');

    cleanup();
});
