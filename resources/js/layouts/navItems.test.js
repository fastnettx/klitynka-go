import { describe, expect, it } from 'vite-plus/test';
import { adminNavItems, navItemsFor } from './navItems';

const labels = (user) => navItemsFor(user).map((item) => item.label);

describe('navItemsFor', () => {
    it('викладач бачить головну, курси, банк задач і профіль, без адмінки', () => {
        expect(labels({ roles: ['teacher'], permissions: ['courses.create', 'problems.create'] })).toEqual([
            'Головна',
            'Курси',
            'Банк задач',
            'Цікаві задачі',
            'Повідомлення',
            'Сповіщення',
            'Профіль',
        ]);
    });

    it('учень банку задач не бачить', () => {
        expect(labels({ roles: ['student'], permissions: [] })).not.toContain('Банк задач');
    });

    it('учень бачить «Сьогодні», прогрес, свої курси й профіль', () => {
        expect(labels({ roles: ['student'], permissions: [] })).toEqual([
            'Сьогодні',
            'Прогрес',
            'Мої курси',
            'Цікаві задачі',
            'Повідомлення',
            'Сповіщення',
            'Профіль',
        ]);
    });

    it('вимкнений розділ «Цікаві задачі» зникає з меню', () => {
        const auth = { roles: ['student'], permissions: [] };

        expect(navItemsFor(auth, 0, false, false).map((item) => item.label)).not.toContain('Цікаві задачі');
        expect(navItemsFor(auth, 0, false, true).map((item) => item.label)).toContain('Цікаві задачі');
    });

    it('«Шкільна програма» бачить учень, чергу відкритих курсів — хто погодився перевіряти', () => {
        const student = { roles: ['student'], permissions: [] };
        const teacher = { roles: ['teacher'], permissions: ['open-reviews.take'] };
        const withFree = (auth, flags) => navItemsFor(auth, 0, false, true, 0, flags).map((item) => item.label);

        expect(withFree(student, { freeLearning: true })).toContain('Шкільна програма');
        expect(withFree(student, { freeLearning: false })).not.toContain('Шкільна програма');
        expect(withFree(teacher, { freeLearning: true })).not.toContain('Шкільна програма');
        expect(withFree(teacher, { openReviews: true })).toContain('Черга відкритих курсів');
        expect(withFree(teacher, {})).not.toContain('Черга відкритих курсів');
    });

    it('«НМТ» бачить лише учень і лише коли розділ увімкнено', () => {
        const paths = (role, nmtEnabled) =>
            navItemsFor({ roles: [role], permissions: [] }, 0, false, true, 0, { nmtEnabled }).map((item) => item.to);

        expect(paths('student', true)).toContain('/nmt');
        expect(paths('student', false)).not.toContain('/nmt');
        expect(paths('teacher', true)).not.toContain('/nmt');
    });

    it('батьки не бачать курсів', () => {
        expect(labels({ roles: ['parent'], permissions: [] })).toEqual([
            'Мій кабінет',
            'Повідомлення',
            'Сповіщення',
            'Профіль',
        ]);
    });

    it('викладач, який водночас учень, бачить курси один раз', () => {
        const items = navItemsFor({ roles: ['teacher', 'student'], permissions: [] });

        expect(items.filter((item) => item.to === '/courses')).toHaveLength(1);
        // На /dashboard у нього кабінет учня, тож пункт один — «Сьогодні».
        expect(items.filter((item) => item.to === '/dashboard').map((item) => item.label)).toEqual(['Сьогодні']);
    });

    it('посилання на адмінку — лише з admin_access', () => {
        const auth = { roles: ['admin'], permissions: ['teacher-applications.view'] };

        expect(navItemsFor(auth, 0, true).map((item) => item.label)).toEqual([
            'Курси',
            'Цікаві задачі',
            'Сповіщення',
            'Профіль',
            'Адмінка',
        ]);
        expect(navItemsFor(auth, 0, true).at(-1).to).toBe('/admin');
        expect(navItemsFor(auth, 0, false).map((item) => item.label)).not.toContain('Адмінка');
    });

    it('лічильник непрочитаних стоїть на пункті «Сповіщення»', () => {
        const items = navItemsFor({ roles: ['student'], permissions: [] }, 3);

        expect(items.find((item) => item.to === '/notifications').badge).toBe(3);
    });
});

describe('adminNavItems', () => {
    it('бере розділи з props, зберігає групу й лічильник і додає дорогу до кабінету', () => {
        const items = adminNavItems([
            {
                key: 'lesson-requests',
                label: 'Заявки на заняття',
                href: '/admin/lesson-requests',
                badge: 2,
                group: null,
            },
            { key: 'roles', label: 'Ролі', href: '/admin/roles', badge: null, group: 'Доступ' },
        ]);

        expect(items.map((item) => [item.to, item.badge, item.group])).toEqual([
            ['/admin/lesson-requests', 2, null],
            ['/admin/roles', 0, 'Доступ'],
            ['/dashboard', undefined, null],
        ]);
    });
});

describe('navItemsFor: повідомлення', () => {
    it('лічильник непрочитаних розмов — на пункті «Повідомлення»', () => {
        const items = navItemsFor({ roles: ['student'], permissions: [] }, 0, false, true, 2);

        expect(items.find((item) => item.to === '/messages').badge).toBe(2);
    });

    it('адміністратор без ролі викладача розмов не веде — пункту немає', () => {
        const items = navItemsFor({ roles: ['admin'], permissions: [] }, 0, true);

        expect(items.map((item) => item.to)).not.toContain('/messages');
    });
});
