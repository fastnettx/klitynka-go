// @vitest-environment jsdom
import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { AppLayout } from '@/layouts/AppLayout';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const STUDENT = { user: { id: 7, name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] };

function renderLayout() {
    const view = () => (
        <ToastProvider>
            <AppLayout title="Сьогодні">
                <p>Вміст</p>
            </AppLayout>
        </ToastProvider>
    );
    const result = render(view());

    return { ...result, rerenderLayout: () => result.rerender(view()) };
}

const reloads = () => visits.filter((visit) => visit.method === 'reload');

function setVisibility(state) {
    Object.defineProperty(document, 'visibilityState', { configurable: true, get: () => state });
}

describe('Дзвіночок сповіщень', () => {
    beforeEach(() => {
        resetInertia();
        router.reload.mockClear();
        setVisibility('visible');
        setPage({ url: '/dashboard', props: { auth: STUDENT, notifications_unread: 3 } });
    });

    afterEach(() => {
        vi.useRealTimers();
        setVisibility('visible');
    });

    it('показує кількість непрочитаних біля дзвіночка й у меню', () => {
        renderLayout();

        // Дзвіночок у верхній смузі й пункт бічного меню.
        const links = screen.getAllByRole('link', { name: 'Сповіщення, 3 непрочитані' });
        expect(links).toHaveLength(2);
        expect(links.map((link) => link.getAttribute('href'))).toEqual(['/notifications', '/notifications']);
    });

    it('без непрочитаних лічильника немає', () => {
        setPage({ url: '/dashboard', props: { auth: STUDENT, notifications_unread: 0 } });
        renderLayout();

        expect(screen.getAllByRole('link', { name: 'Сповіщення' })).toHaveLength(2);
        expect(screen.queryByText(/непрочитан/)).toBeNull();
    });

    it('раз на хвилину перепитує лише лічильники', async () => {
        vi.useFakeTimers();
        respondWith(({ method }) => (method === 'reload' ? { props: { notifications_unread: 5 } } : {}));
        const { rerenderLayout } = renderLayout();

        await act(async () => {
            await vi.advanceTimersByTimeAsync(59_000);
        });
        expect(reloads()).toHaveLength(0);

        await act(async () => {
            await vi.advanceTimersByTimeAsync(1_000);
        });
        expect(reloads()).toHaveLength(1);
        expect(reloads()[0].only).toEqual(['notifications_unread', 'messages_unread']);

        rerenderLayout();
        expect(screen.getAllByRole('link', { name: 'Сповіщення, 5 непрочитаних' })).toHaveLength(2);
    });

    it('у прихованій вкладці не питає, а повернувшись — питає одразу, один раз', async () => {
        vi.useFakeTimers();
        renderLayout();

        setVisibility('hidden');
        await act(async () => {
            await vi.advanceTimersByTimeAsync(60_000);
        });
        expect(reloads()).toHaveLength(0);

        setVisibility('visible');
        act(() => {
            window.dispatchEvent(new Event('focus'));
            document.dispatchEvent(new Event('visibilitychange'));
        });

        expect(reloads()).toHaveLength(1);
        expect(reloads()[0].only).toEqual(['notifications_unread', 'messages_unread']);
    });
});
