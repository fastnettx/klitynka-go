// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Profile/Show';
import { resetInertia, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const SETTINGS = {
    assignment_issued: true,
    deadline_soon: true,
    submission_returned: true,
    submission_graded: true,
    comment_added: true,
    parent_linked: true,
    weekly_digest: true,
};

function renderProfile(props = {}) {
    return render(
        <ToastProvider>
            <Show
                emailNotifications={SETTINGS}
                googleLinked={false}
                hasPassword
                profile={{ name: 'Олена', email: 'olena@example.com', avatar_url: null, roles: ['student'] }}
                {...props}
            />
        </ToastProvider>,
    );
}

describe('Профіль', () => {
    beforeEach(() => {
        resetInertia();
        setPage({
            url: '/profile',
            props: {
                auth: { user: { name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] },
            },
        });
    });

    it('без пароля немає поля поточного пароля, і сервер його не отримує', () => {
        renderProfile({ hasPassword: false, googleLinked: true });

        expect(screen.queryByLabelText('Поточний пароль')).toBeNull();
        expect(screen.getByRole('heading', { name: 'Задати пароль' })).toBeTruthy();

        fireEvent.change(screen.getByLabelText('Новий пароль'), { target: { value: 'new-password' } });
        fireEvent.change(screen.getByLabelText('Повторіть пароль'), { target: { value: 'new-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'Задати пароль' }));

        expect(visits[0]).toEqual({
            method: 'put',
            url: '/profile/password',
            data: { password: 'new-password', password_confirmation: 'new-password' },
        });
    });

    it('без пароля Google не відвʼязати — і пояснюємо чому', () => {
        renderProfile({ hasPassword: false, googleLinked: true });

        expect(screen.getByRole('button', { name: 'Відвʼязати Google' }).disabled).toBe(true);
        expect(screen.getByText(/Щоб відвʼязати Google, спершу задайте пароль/)).toBeTruthy();
    });

    it('з паролем є поле поточного пароля й відвʼязка доступна', () => {
        renderProfile({ googleLinked: true });

        expect(screen.getByLabelText('Поточний пароль')).toBeTruthy();
        expect(screen.getByRole('button', { name: 'Відвʼязати Google' }).disabled).toBe(false);
    });

    it('сповіщення: учень бачить «Привʼязано батьків», але не «Тиждень дитини»; зберігаються всі сім', () => {
        renderProfile();

        expect(screen.getByLabelText('Привʼязано батьків')).toBeTruthy();
        expect(screen.queryByLabelText('Тиждень дитини')).toBeNull();

        fireEvent.click(screen.getByLabelText('Нове завдання'));
        fireEvent.click(screen.getAllByRole('button', { name: 'Зберегти' })[1]);

        expect(visits[0]).toEqual({
            method: 'put',
            url: '/profile/notification-settings',
            data: { email: { ...SETTINGS, assignment_issued: false } },
        });
    });
});
