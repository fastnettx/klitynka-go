// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Show from '@/pages/Profile/Show';
import { resetInertia, respondWith, router, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const SETTINGS = {
    assignment_issued: true,
    deadline_soon: true,
    submission_returned: true,
    submission_graded: true,
    comment_added: true,
    message_received: true,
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

    it('сповіщення: учень бачить «Привʼязано батьків», але не «Тиждень дитини»; зберігаються всі вісім', () => {
        renderProfile();

        expect(screen.getByLabelText('Привʼязано батьків')).toBeTruthy();
        expect(screen.queryByLabelText('Тиждень дитини')).toBeNull();

        fireEvent.click(screen.getByLabelText('Нове завдання'));
        fireEvent.click(screen.getAllByRole('button', { name: 'Зберегти' })[1]);

        expect(visits[0]).toEqual({
            method: 'put',
            url: '/profile/email-notifications',
            data: { email: { ...SETTINGS, assignment_issued: false } },
        });
    });

    it('сповіщення: збережене на сервері стає новою точкою відліку, зміни поза формою підхоплюються', () => {
        const view = (settings) => (
            <ToastProvider>
                <Show
                    emailNotifications={settings}
                    googleLinked={false}
                    hasPassword
                    profile={{ name: 'Олена', email: 'olena@example.com', avatar_url: null, roles: ['student'] }}
                />
            </ToastProvider>
        );
        const { rerender } = render(view({ ...SETTINGS, comment_added: false }));
        const section = screen.getByRole('heading', { name: 'Сповіщення', level: 2 }).closest('section');
        const submit = within(section).getByRole('button', { name: 'Зберегти' });

        expect(screen.getByLabelText('Нові коментарі').checked).toBe(false);
        expect(submit.disabled).toBe(true);

        rerender(view(SETTINGS));

        expect(screen.getByLabelText('Нові коментарі').checked).toBe(true);
        expect(submit.disabled).toBe(true);
    });

    it('батьки бачать лише тижневий лист і не мають розділу «Батьки»', () => {
        renderProfile({ profile: { name: 'Ірина', email: 'iryna@example.com', avatar_url: null, roles: ['parent'] } });

        const notifications = screen.getByRole('heading', { name: 'Сповіщення', level: 2 }).closest('section');
        expect(
            within(notifications)
                .getAllByRole('checkbox')
                .map((box) => box.name),
        ).toEqual(['weekly_digest']);
        expect(screen.queryByRole('region', { name: 'Батьки' })).toBeNull();
    });
});

const IRYNA = { id: 30, name: 'Ірина Коваль', email: 'iryna@example.com', linked_at: '2026-12-05T10:00:00Z' };

describe('Профіль — батьки', () => {
    beforeEach(() => {
        resetInertia();
        router.reload.mockClear();
        setPage({
            url: '/profile',
            props: {
                auth: { user: { name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] },
            },
        });
    });

    it('учень отримує код: запит на сервер, код приходить у props', () => {
        const { rerender } = render(
            <ToastProvider>
                <Show
                    emailNotifications={SETTINGS}
                    googleLinked={false}
                    hasPassword
                    parents={{ code: null, parents: [IRYNA], max_parents: 4 }}
                    profile={{ name: 'Олена', email: 'olena@example.com', avatar_url: null, roles: ['student'] }}
                />
            </ToastProvider>,
        );
        const section = screen.getByRole('region', { name: 'Батьки' });

        expect(within(section).getByText('iryna@example.com')).toBeTruthy();
        expect(within(section).getByText('Код одноразовий і діє 7 днів.')).toBeTruthy();

        fireEvent.click(within(section).getByRole('button', { name: 'Отримати код' }));
        expect(visits[0]).toMatchObject({ method: 'post', url: '/profile/parent-code' });

        rerender(
            <ToastProvider>
                <Show
                    emailNotifications={SETTINGS}
                    googleLinked={false}
                    hasPassword
                    parents={{
                        code: { code: 'K7M2QXPA', expires_at: '2026-12-14T10:00:00Z' },
                        parents: [IRYNA],
                        max_parents: 4,
                    }}
                    profile={{ name: 'Олена', email: 'olena@example.com', avatar_url: null, roles: ['student'] }}
                />
            </ToastProvider>,
        );

        expect(within(section).getByText('K7M2 QXPA')).toBeTruthy();
        expect(within(section).getByRole('button', { name: 'Новий код' })).toBeTruthy();
    });

    it('відмову сервера показує в розділі', () => {
        respondWith(() => ({
            errors: { code: 'You already have the maximum number of linked parents. Unlink someone first.' },
        }));
        renderProfile({ parents: { code: null, parents: [], max_parents: 4 } });

        const section = screen.getByRole('region', { name: 'Батьки' });
        fireEvent.click(within(section).getByRole('button', { name: 'Отримати код' }));

        expect(
            within(section).getByText(
                'Привʼязано вже чотири акаунти батьків. Щоб видати новий код, спершу відвʼяжіть когось.',
            ),
        ).toBeTruthy();
        expect(within(section).getByRole('button', { name: 'Отримати код' }).disabled).toBe(false);
    });

    it('копіює код і каже про це', async () => {
        const writeText = vi.fn(async () => {});
        Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
        renderProfile({
            parents: { code: { code: 'K7M2QXPA', expires_at: '2026-12-14T10:00:00Z' }, parents: [], max_parents: 4 },
        });

        fireEvent.click(screen.getByRole('button', { name: 'Скопіювати код для батьків' }));

        expect(await screen.findByText('Код K7M2QXPA скопійовано')).toBeTruthy();
        expect(writeText).toHaveBeenCalledWith('K7M2QXPA');
    });

    it('відвʼязує батьків після підтвердження', async () => {
        renderProfile({ parents: { code: null, parents: [IRYNA], max_parents: 4 } });

        const section = screen.getByRole('region', { name: 'Батьки' });
        fireEvent.click(within(section).getByRole('button', { name: 'Відвʼязати' }));
        const dialog = await screen.findByRole('dialog', { name: 'Відвʼязати акаунт батьків?' });
        expect(within(dialog).getByText(/Ірина Коваль \(iryna@example.com\) одразу перестане бачити/)).toBeTruthy();

        fireEvent.click(within(dialog).getByRole('button', { name: 'Відвʼязати' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(visits[0]).toMatchObject({ method: 'delete', url: '/profile/parents/30' });
    });

    it('чотири батьки — код не видається, пояснення поруч', () => {
        const parents = [1, 2, 3, 4].map((id) => ({ ...IRYNA, id, email: `p${id}@example.com` }));
        renderProfile({ parents: { code: null, parents, max_parents: 4 } });

        const section = screen.getByRole('region', { name: 'Батьки' });
        expect(within(section).getByText(/Привʼязано вже 4 акаунти батьків/)).toBeTruthy();
        expect(within(section).getByRole('button', { name: 'Отримати код' }).disabled).toBe(true);
    });

    it('повернувшись у вкладку, учень перечитує лише розділ «Батьки»', () => {
        const now = vi.spyOn(Date, 'now').mockReturnValue(1_000_000);
        renderProfile({ parents: { code: null, parents: [], max_parents: 4 } });

        now.mockReturnValue(1_010_000);
        fireEvent.focus(window);
        document.dispatchEvent(new Event('visibilitychange'));

        const reloads = visits.filter((visit) => visit.method === 'reload');
        // Лічильник сповіщень у макеті перепитується тим самим поверненням.
        expect(reloads.map((visit) => visit.only)).toContainEqual(['parents']);
        expect(reloads.filter((visit) => visit.only?.[0] === 'parents')).toHaveLength(1);
        now.mockRestore();
    });
});
