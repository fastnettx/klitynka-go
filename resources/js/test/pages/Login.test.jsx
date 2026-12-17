// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Login from '@/pages/Auth/Login';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function renderLogin() {
    return render(
        <ToastProvider>
            <Login />
        </ToastProvider>,
    );
}

function signIn(email = 'New@Example.com') {
    fireEvent.change(screen.getByLabelText('Пошта'), { target: { value: email } });
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'secret-pass' } });
    fireEvent.click(screen.getByRole('button', { name: 'Увійти' }));
}

describe('Вхід', () => {
    beforeEach(() => resetInertia());

    it('показує помилку сервера під полем українською', () => {
        respondWith(() => ({ errors: { email: 'The provided credentials are incorrect.' } }));
        renderLogin();

        signIn();

        expect(screen.getByText('Неправильна пошта або пароль.')).toBeTruthy();
        expect(screen.queryByText(/provided credentials/)).toBeNull();
        expect(visits[0]).toMatchObject({ method: 'post', url: '/login' });
    });

    it('для непідтвердженої пошти пропонує надіслати лист ще раз на введену адресу', () => {
        respondWith(({ url }) =>
            url === '/login' ? { errors: { email: 'Your email address is not verified.' } } : { flash: {} },
        );
        renderLogin();

        signIn('New@Example.com');

        expect(screen.getByText(/Спершу підтвердьте пошту/)).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати лист ще раз' }));

        expect(visits[1]).toEqual({
            method: 'post',
            url: '/email/verification-notification',
            data: { email: 'new@example.com' },
        });
        expect(screen.getByRole('button', { name: 'Лист надіслано' }).disabled).toBe(true);
        expect(screen.getByText(/ми надіслали новий лист/)).toBeTruthy();
    });

    it('показує причину невдалого входу через Google', () => {
        setPage({ flash: { google_error: 'google_denied' } });
        renderLogin();

        expect(screen.getByRole('alert').textContent).toContain('Ви скасували вхід через Google.');
        expect(screen.getByRole('link', { name: /Увійти через Google/ }).getAttribute('href')).toBe(
            '/auth/google/redirect',
        );
    });

    it('невідомий код Google — загальний текст, флеш-статус і помилка — перекладені', () => {
        setPage({
            flash: {
                google_error: 'something_new',
                status: 'Password changed. You can sign in now.',
                error: 'This account has been deactivated.',
            },
        });
        renderLogin();

        expect(screen.getByText('Не вдалося увійти через Google. Спробуйте ще раз.')).toBeTruthy();
        expect(screen.getByText('Пароль змінено. Тепер можна увійти.')).toBeTruthy();
        expect(screen.getByText('Цей акаунт вимкнено. Зверніться до адміністратора.')).toBeTruthy();
    });
});
