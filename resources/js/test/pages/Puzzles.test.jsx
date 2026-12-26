// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import Index from '@/pages/Puzzles/Index';
import Leaderboard from '@/pages/Puzzles/Leaderboard';
import Show from '@/pages/Puzzles/Show';
import { resetInertia, respondWith, setPage, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const STUDENT = { user: { id: 7, name: 'Олена', email: 'olena@example.com' }, roles: ['student'], permissions: [] };

const puzzle = (overrides = {}) => ({
    id: 3,
    title: 'Равлик на стовпі',
    statement: 'На який день равлик добереться до вершини?',
    answer_type: 'number',
    options: null,
    difficulty: 2,
    is_archived: false,
    figures: [],
    hint: null,
    solution: null,
    ...overrides,
});

const state = (overrides = {}) => ({
    is_solved: false,
    stars: 0,
    attempts: 0,
    solved_at: null,
    retry_at: null,
    retry_in: 0,
    ...overrides,
});

const badges = [
    {
        key: 'first_puzzle',
        title: 'Перша головоломка',
        description: 'Розвʼязати першу.',
        awarded_at: '2026-12-01T10:00:00Z',
    },
    { key: 'solved_5', title: 'Пʼять головоломок', description: 'Розвʼязати 5.', awarded_at: null },
];

const wrap = (node) => render(<ToastProvider>{node}</ToastProvider>);

describe('Цікаві задачі', () => {
    beforeEach(() => {
        resetInertia();
        setPage({ props: { auth: STUDENT } });
    });

    it('список показує зірки учня, відзнаки й шлях до безкоштовного заняття', () => {
        wrap(
            <Index
                bonus={{ threshold: 50, next_at: 50, remaining: 38, lessons: [] }}
                can={{ solve: true }}
                courses={[{ id: 4, title: 'Алгебра 8' }]}
                filters={{ show: 'all' }}
                puzzles={[
                    { id: 3, title: 'Равлик на стовпі', difficulty: 2, is_solved: true, is_archived: false },
                    { id: 5, title: 'Нулі факторіала', difficulty: 3, is_solved: false, is_archived: false },
                ]}
                summary={{ stars: 12, solved: 6, badges }}
            />,
        );

        expect(screen.getByRole('link', { name: /Равлик на стовпі/ }).getAttribute('href')).toBe('/puzzles/3');
        expect(within(screen.getByRole('link', { name: /Равлик на стовпі/ })).getByText(/Розвʼязано/)).toBeTruthy();
        expect(screen.getByText(/До наступного лишилось 38 зірок/)).toBeTruthy();
        expect(screen.getByText(/1 з 2/)).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Рейтинг: Алгебра 8' }).getAttribute('href')).toBe(
            '/courses/4/leaderboard',
        );
    });

    it('фільтр «Не розвʼязані» йде в адресу', () => {
        wrap(
            <Index
                can={{ solve: true }}
                filters={{ show: 'all' }}
                puzzles={[]}
                summary={{ stars: 0, solved: 0, badges }}
            />,
        );

        fireEvent.click(screen.getByRole('tab', { name: 'Не розвʼязані' }));

        expect(visits.at(-1)).toMatchObject({ method: 'get', url: '/puzzles?show=unsolved' });
    });

    it('викладач бачить список без зірок і вкладок', () => {
        wrap(<Index can={{ solve: false }} filters={{ show: 'all' }} puzzles={[]} summary={null} />);

        expect(screen.queryByRole('tab')).toBeNull();
        expect(screen.getByText('Головоломок поки немає')).toBeTruthy();
    });

    it('відповідь шлеться як є, а помилка сервера показується українською', () => {
        respondWith(() => ({ errors: { value: 'Wait a little before the next attempt.' } }));
        wrap(<Show can={{ solve: true }} next={null} puzzle={puzzle()} state={state()} />);

        const submit = screen.getByRole('button', { name: 'Перевірити' });
        expect(submit.disabled).toBe(true);

        fireEvent.change(screen.getByLabelText('Ваша відповідь'), { target: { value: '8' } });
        fireEvent.click(submit);

        expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/puzzles/3/answers', data: { value: '8' } });
        expect(screen.getByText('Зачекайте пів хвилини перед наступною спробою.')).toBeTruthy();
    });

    it('після помилки кнопка чекає паузу, а підказку можна відкрити', () => {
        setPage({
            flash: { puzzle_result: { correct: false, stars: 0, badges: [], bonus_lesson: false } },
            props: { auth: STUDENT },
        });
        const retryAt = new Date(Date.now() + 20_000).toISOString();
        wrap(
            <Show
                can={{ solve: true }}
                next={null}
                puzzle={puzzle({ hint: 'Останнього дня равлик не сповзає.' })}
                state={state({ attempts: 1, retry_at: retryAt, retry_in: 20 })}
            />,
        );

        expect(screen.getByText(/Поки що неправильно/)).toBeTruthy();
        expect(screen.getByRole('button', { name: /Наступна спроба через \d+ с/ }).disabled).toBe(true);
        expect(screen.queryByText('Останнього дня равлик не сповзає.')).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Показати підказку' }));

        expect(screen.getByText('Останнього дня равлик не сповзає.')).toBeTruthy();
    });

    it('правильна відповідь показує зірки, нову відзнаку, заняття й розвʼязок', () => {
        setPage({
            flash: {
                puzzle_result: {
                    correct: true,
                    stars: 2,
                    badges: [{ key: 'solved_5', title: 'Пʼять головоломок' }],
                    bonus_lesson: true,
                },
            },
            props: { auth: STUDENT },
        });
        wrap(
            <Show
                can={{ solve: true }}
                next={{ id: 5, title: 'Нулі факторіала' }}
                puzzle={puzzle({ solution: 'На восьмий день.' })}
                state={state({ is_solved: true, stars: 2, attempts: 2 })}
            />,
        );

        expect(screen.getByText(/Ви отримали 2 зірки/)).toBeTruthy();
        expect(screen.getByText(/Нова відзнака: «Пʼять головоломок»/)).toBeTruthy();
        expect(screen.getByText(/Ви заробили безкоштовне заняття/)).toBeTruthy();
        expect(screen.getByText('На восьмий день.')).toBeTruthy();
        expect(screen.queryByRole('button', { name: 'Перевірити' })).toBeNull();
        expect(screen.getByRole('link', { name: 'Наступна: Нулі факторіала' }).getAttribute('href')).toBe('/puzzles/5');
    });

    it('викладач переглядає головоломку без поля відповіді', () => {
        wrap(<Show can={{ solve: false }} next={null} puzzle={puzzle({ hint: 'Підказка.' })} state={state()} />);

        expect(screen.queryByRole('button', { name: 'Перевірити' })).toBeNull();
        expect(screen.getByText('Підказка.')).toBeTruthy();
        expect(screen.getByText(/лише переглядаєте головоломку/)).toBeTruthy();
    });

    it('гість розвʼязує без акаунта й бачить запрошення зберегти зірки', () => {
        setPage({ props: { auth: { user: null, roles: [], permissions: [] }, puzzles_enabled: true } });
        wrap(
            <Show
                can={{ solve: true }}
                guest
                next={{ id: 5, path: '/puzzles/5-nuli', title: 'Нулі факторіала' }}
                puzzle={puzzle()}
                state={state({ is_solved: true, stars: 2, attempts: 1 })}
            />,
        );

        expect(screen.getByText(/2 зірки за цю головоломку поки не збережено/)).toBeTruthy();
        expect(screen.getAllByRole('link', { name: 'Зареєструватися' }).length).toBeGreaterThan(0);
        expect(screen.getByRole('link', { name: 'Наступна: Нулі факторіала' }).getAttribute('href')).toBe(
            '/puzzles/5-nuli',
        );
        // Гість — у відкритому каркасі, без меню кабінету.
        expect(screen.queryByRole('navigation', { name: 'Головне меню' })).toBeNull();
    });

    it('список гостя: зірки із сесії й посилання з назвою в адресі', () => {
        setPage({ props: { auth: { user: null, roles: [], permissions: [] }, puzzles_enabled: true } });
        wrap(
            <Index
                can={{ solve: true }}
                guest
                puzzles={[{ id: 3, path: '/puzzles/3-sirnyky', title: 'Сірники', difficulty: 1, is_solved: true }]}
                summary={{ stars: 1, solved: 1, badges: [] }}
            />,
        );

        expect(screen.getByText(/У вас 1 зірка, але вони не збережені/)).toBeTruthy();
        expect(screen.getByRole('link', { name: /Сірники/ }).getAttribute('href')).toBe('/puzzles/3-sirnyky');
    });

    it('рейтинг виділяє учня, а викладач відмічає проведене заняття', () => {
        const rows = [
            { rank: 1, user_id: 9, name: 'Максим Шевчук', avatar_url: null, stars: 14, solved: 7 },
            { rank: 2, user_id: 7, name: 'Олена Коваль', avatar_url: null, stars: 5, solved: 3 },
        ];
        const { unmount } = wrap(
            <Leaderboard
                bonus_lessons={null}
                can={{ redeem: false }}
                course={{ id: 4, title: 'Алгебра 8' }}
                me={7}
                rows={rows}
            />,
        );

        expect(screen.getByText('— це ви')).toBeTruthy();
        expect(screen.queryByText('Безкоштовні заняття учнів')).toBeNull();
        unmount();

        wrap(
            <Leaderboard
                bonus_lessons={[
                    {
                        id: 2,
                        stars_threshold: 50,
                        earned_at: '2026-12-01T10:00:00Z',
                        redeemed_at: null,
                        student_name: 'Максим Шевчук',
                    },
                ]}
                can={{ redeem: true }}
                course={{ id: 4, title: 'Алгебра 8' }}
                me={1}
                rows={rows}
            />,
        );
        fireEvent.click(screen.getByRole('button', { name: 'Проведено' }));

        expect(visits.at(-1)).toMatchObject({ method: 'post', url: '/bonus-lessons/2/redemption' });
    });
});
