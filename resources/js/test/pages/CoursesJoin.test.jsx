// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Join from '@/pages/Courses/Join';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function renderJoin(props = {}) {
    return render(
        <ToastProvider>
            <Join code="" {...props} />
        </ToastProvider>,
    );
}

describe('Приєднатися до курсу', () => {
    beforeEach(() => {
        resetInertia();
        setPage({
            url: '/join',
            props: {
                auth: { user: { name: 'Іван', email: 'ivan@example.com' }, roles: ['student'], permissions: [] },
            },
        });
    });

    it('учень вводить код групи й потрапляє в курс', () => {
        renderJoin();

        const input = screen.getByLabelText('Код курсу');

        fireEvent.change(input, { target: { value: 'k7m2qx ' } });
        expect(input.value).toBe('K7M2QX ');

        fireEvent.click(screen.getByRole('button', { name: 'Приєднатися' }));

        expect(visits).toEqual([{ method: 'post', url: '/join', data: { code: 'K7M2QX' } }]);
    });

    it('код із посилання викладача вже в полі', () => {
        renderJoin({ code: 'p3q4rs' });

        expect(screen.getByLabelText('Код курсу').value).toBe('P3Q4RS');
    });

    it('показує відмову сервера біля поля', () => {
        respondWith(() => ({ errors: { code: 'This code does not work. Check it with your teacher.' } }));
        renderJoin({ code: 'ZZZZZZ' });

        fireEvent.click(screen.getByRole('button', { name: 'Приєднатися' }));

        expect(screen.getByText('Цей код не підходить. Перевірте його у викладача.')).toBeTruthy();
    });

    it('забагато спроб — зрозумілий текст', () => {
        respondWith(() => ({ errors: { code: 'Too Many Attempts.' } }));
        renderJoin({ code: 'ZZZZZZ' });

        fireEvent.click(screen.getByRole('button', { name: 'Приєднатися' }));

        expect(screen.getByText('Забагато спроб. Зачекайте хвилину й спробуйте ще раз.')).toBeTruthy();
    });

    it('порожній код не надсилається', () => {
        renderJoin();

        fireEvent.change(screen.getByLabelText('Код курсу'), { target: { value: '   ' } });
        fireEvent.click(screen.getByRole('button', { name: 'Приєднатися' }));

        expect(visits).toHaveLength(0);
        expect(screen.getByText('Введіть код, який дав викладач.')).toBeTruthy();
    });
});
