import inertia from '@inertiajs/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { fileURLToPath } from 'node:url';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig(({ isSsrBuild }) => ({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: [
            '**/*.md',
            '.claude/**',
            'docker-compose.yml',
            // YAML деплою — у звичному для Compose стилі (2 пробіли, подвійні лапки).
            'deploy/**',
            'resources/views/**',
            'resources/css/**',
            'resources/js/components/**',
        ],
    },
    resolve: {
        alias: { '@': fileURLToPath(new URL('./resources/js', import.meta.url)) },
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/js/app.jsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
    ]),
    test: {
        // За замовчуванням — node: чиста логіка з utils DOM не потребує.
        // Тести компонентів самі вмикають jsdom першим рядком `// @vitest-environment jsdom`.
        environment: 'node',
        include: ['resources/js/**/*.test.{js,jsx}'],
        setupFiles: ['resources/js/test/setup.js'],
    },
    ssr: isSsrBuild ? { noExternal: true } : undefined,
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
}));
