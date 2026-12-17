// @vitest-environment jsdom
import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { useFlashToasts } from '@/layouts/useFlashToasts';
import { resetInertia, setPage } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function Probe({ options }) {
    useFlashToasts(options);

    return null;
}

function renderProbe(options) {
    return render(
        <ToastProvider>
            <Probe options={options} />
        </ToastProvider>,
    );
}

describe('useFlashToasts', () => {
    beforeEach(() => resetInertia());

    it('toast показує як є, а англійський error перекладає', async () => {
        setPage({ flash: { toast: 'Імʼя збережено.', error: 'This account has been deactivated.' } });
        renderProbe();

        expect(await screen.findByText('Імʼя збережено.')).toBeTruthy();
        expect(await screen.findByText('Цей акаунт вимкнено. Зверніться до адміністратора.')).toBeTruthy();
    });

    it('неперекладену помилку не показує англійською', async () => {
        setPage({ flash: { error: 'Something unexpected happened.' } });
        renderProbe();

        expect(await screen.findByText('Щось пішло не так. Спробуйте ще раз.')).toBeTruthy();
        expect(screen.queryByText('Something unexpected happened.')).toBeNull();
    });

    it('з { errors: false } помилку не показує — її показує форма', () => {
        setPage({ flash: { error: 'This account has been deactivated.' } });
        renderProbe({ errors: false });

        expect(screen.queryByText(/Цей акаунт вимкнено/)).toBeNull();
    });
});
