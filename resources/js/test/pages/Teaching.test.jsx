// @vitest-environment jsdom
import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Teaching from '@/pages/Teaching/Show';
import { resetInertia } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const renderPage = (props) =>
    render(
        <ToastProvider>
            <Teaching {...props} />
        </ToastProvider>,
    );

describe('Стати викладачем', () => {
    beforeEach(() => resetInertia());

    it.each([
        ['guest', 'Подати заявку', '/register'],
        ['newcomer', 'Подати заявку', '/onboarding/teacher'],
        ['applicant', 'Переглянути мою заявку', '/application'],
        ['teacher', 'Перейти до курсів', '/courses'],
    ])('%s бачить «%s»', (viewer, name, href) => {
        renderPage({ viewer, waiting: 0 });

        expect(screen.getByRole('link', { name }).getAttribute('href')).toBe(href);
    });

    it('учню пояснює про окремий акаунт і кнопки заявки не дає', () => {
        renderPage({ viewer: 'other', waiting: 0 });

        expect(screen.getByText(/вже є інша роль/)).toBeTruthy();
        expect(screen.queryByRole('link', { name: 'Подати заявку' })).toBeNull();
    });

    it('показує, скільки робіт чекає; без відкритих курсів про них мовчить', () => {
        const { unmount } = renderPage({ waiting: 21 });
        expect(screen.getByText('Зараз чекає 21 робота.')).toBeTruthy();
        unmount();

        renderPage({ waiting: null });
        expect(screen.queryByText(/Шкільної програми/)).toBeNull();
    });
});
