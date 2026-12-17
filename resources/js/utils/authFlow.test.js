import { describe, expect, it } from 'vite-plus/test';
import { accountStage, can, canReapply, hasRole, homePathFor, STAGE } from './authFlow';

const user = (overrides = {}) => ({ roles: [], all_permissions: [], teacher_application: null, ...overrides });

describe('accountStage і homePathFor', () => {
    it('гість іде на вхід', () => {
        expect(accountStage(null)).toBe(STAGE.guest);
        expect(homePathFor(null)).toBe('/login');
    });

    it('без ролі й заявки — онбординг', () => {
        expect(homePathFor(user())).toBe('/onboarding');
    });

    it('скасована заявка повертає на вибір ролі', () => {
        expect(homePathFor(user({ teacher_application: { status: 'cancelled' } }))).toBe('/onboarding');
    });

    it('заявка на розгляді чи відхилена — екран заявки', () => {
        expect(accountStage(user({ teacher_application: { status: 'pending' } }))).toBe(STAGE.applicationPending);
        expect(accountStage(user({ teacher_application: { status: 'rejected' } }))).toBe(STAGE.applicationRejected);
        expect(homePathFor(user({ teacher_application: { status: 'pending' } }))).toBe('/application');
    });

    it('викладач — на головну, адмін — до курсів, учень і батьки — у кабінет', () => {
        expect(homePathFor(user({ roles: [{ name: 'teacher' }] }))).toBe('/dashboard');
        expect(homePathFor(user({ roles: [{ name: 'admin' }] }))).toBe('/courses');
        expect(homePathFor(user({ roles: [{ name: 'student' }] }))).toBe('/dashboard');
        expect(homePathFor(user({ roles: [{ name: 'parent' }] }))).toBe('/dashboard');
        // На /dashboard у викладача-учня кабінет учня, тож він починає з курсів.
        expect(homePathFor(user({ roles: [{ name: 'teacher' }, { name: 'student' }] }))).toBe('/courses');
    });

    it('роль важливіша за стару заявку', () => {
        const approved = user({ roles: [{ name: 'teacher' }], teacher_application: { status: 'approved' } });

        expect(accountStage(approved)).toBe(STAGE.ready);
    });
});

describe('права', () => {
    it('can і hasRole читають поля /me', () => {
        const teacher = user({ roles: [{ name: 'teacher' }], all_permissions: ['courses.create'] });

        expect(can(teacher, 'courses.create')).toBe(true);
        expect(can(teacher, 'users.view')).toBe(false);
        expect(hasRole(teacher, 'teacher')).toBe(true);
        expect(can(null, 'courses.create')).toBe(false);
    });
});

describe('canReapply', () => {
    const now = new Date('2026-12-10T12:00:00Z');

    it('до кінця паузи — ні, після — так', () => {
        expect(canReapply({ status: 'rejected', reapply_available_at: '2026-12-12T09:00:00Z' }, now)).toBe(false);
        expect(canReapply({ status: 'rejected', reapply_available_at: '2026-12-09T09:00:00Z' }, now)).toBe(true);
    });

    it('без відхиленої заявки обмежень немає', () => {
        expect(canReapply(null, now)).toBe(true);
        expect(canReapply({ status: 'cancelled' }, now)).toBe(true);
    });
});
