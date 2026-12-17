import { describe, expect, it } from 'vite-plus/test';
import { adminNavItemsFor, navItemsFor } from './navItems';

const labels = (user) => navItemsFor(user).map((item) => item.label);

describe('navItemsFor', () => {
    it('викладач бачить головну, курси, банк задач і профіль, без адмінки', () => {
        expect(labels({ roles: ['teacher'], permissions: ['courses.create', 'problems.create'] })).toEqual([
            'Головна',
            'Курси',
            'Банк задач',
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
            'Сповіщення',
            'Профіль',
        ]);
    });

    it('батьки не бачать курсів', () => {
        expect(labels({ roles: ['parent'], permissions: [] })).toEqual(['Мій кабінет', 'Сповіщення', 'Профіль']);
    });

    it('викладач, який водночас учень, бачить курси один раз', () => {
        const items = navItemsFor({ roles: ['teacher', 'student'], permissions: [] });

        expect(items.filter((item) => item.to === '/courses')).toHaveLength(1);
        // На /dashboard у нього кабінет учня, тож пункт один — «Сьогодні».
        expect(items.filter((item) => item.to === '/dashboard').map((item) => item.label)).toEqual(['Сьогодні']);
    });

    it('адміністратор отримує посилання на заявки в адмінці', () => {
        const items = navItemsFor({ roles: ['admin'], permissions: ['teacher-applications.view'] });

        expect(items.map((item) => item.label)).toEqual(['Курси', 'Сповіщення', 'Профіль', 'Заявки викладачів']);
        expect(items.at(-1).to).toBe('/admin/teacher-applications');
    });

    it('лічильник непрочитаних стоїть на пункті «Сповіщення»', () => {
        const items = navItemsFor({ roles: ['student'], permissions: [] }, 3);

        expect(items.find((item) => item.to === '/notifications').badge).toBe(3);
    });
});

describe('adminNavItemsFor', () => {
    it('показує лише розділи, на які є право, і дорогу назад до кабінету', () => {
        const items = adminNavItemsFor({ roles: ['admin'], permissions: ['users.view', 'lesson-requests.view'] });

        expect(items.map((item) => item.to)).toEqual(['/admin/users', '/admin/lesson-requests', '/courses']);
    });
});
