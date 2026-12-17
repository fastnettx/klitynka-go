import '@fontsource-variable/manrope';
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { ToastProvider } from '@/components/Toast/ToastProvider';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#1d3fa8',
    },
    // Повідомлення внизу екрана переживають перехід між сторінками.
    withApp: (app) => <ToastProvider>{app}</ToastProvider>,
});
