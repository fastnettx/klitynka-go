// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Register from '@/pages/Auth/Register';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function renderRegister() {
    return render(
        <ToastProvider>
            <Register />
        </ToastProvider>,
    );
}

describe('Реєстрація', () => {
    beforeEach(() => resetInertia());

    it('після реєстрації показує «Перевірте пошту» з адресою з флешу', () => {
        setPage({ flash: { registered: 'olena@example.com' } });
        renderRegister();

        expect(screen.getByRole('heading', { name: 'Перевірте пошту' })).toBeTruthy();
        expect(screen.getByText('olena@example.com')).toBeTruthy();
        expect(screen.queryByLabelText('Пошта')).toBeNull();
    });

    it('екран лишається після повторного листа, хоча флеш уже порожній', () => {
        setPage({ flash: { registered: 'olena@example.com' } });
        respondWith(() => ({
            flash: { status: 'If the address is registered and not yet confirmed, we have sent a new email.' },
        }));
        renderRegister();

        fireEvent.click(screen.getByRole('button', { name: 'Надіслати лист ще раз' }));

        expect(visits[0].data).toEqual({ email: 'olena@example.com' });
        expect(screen.getByRole('heading', { name: 'Перевірте пошту' })).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Лист надіслано' })).toBeTruthy();
    });

    it('без флешу показує форму й перекладає помилки полів', () => {
        respondWith(() => ({ errors: { email: 'The email has already been taken.' } }));
        renderRegister();

        fireEvent.click(screen.getByRole('button', { name: 'Створити акаунт' }));

        expect(screen.getByText('Таке значення вже використовується.')).toBeTruthy();
    });
});
