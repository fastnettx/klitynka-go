import { describe, expect, it } from 'vite-plus/test';
import { courseAbilities } from './courseAbilities';

const user = (permissions = []) => ({ roles: [], all_permissions: permissions });

describe('courseAbilities', () => {
    it('викладач курсу може все', () => {
        expect(Object.values(courseAbilities({ my_role: 'teacher' }, user())).every(Boolean)).toBe(true);
    });

    it('асистент без обмежень бачить усіх учнів, але не керує групами й налаштуваннями', () => {
        expect(courseAbilities({ my_role: 'assistant', my_group_ids: [] }, user())).toEqual({
            update: false,
            archive: false,
            delete: false,
            manageTopics: true,
            viewMembers: true,
            manageMembers: false,
            viewStudents: true,
            manageStudents: false,
            manageNotes: false,
            viewIndividuals: true,
            manageAssignments: true,
            review: true,
            gradebook: true,
            manageGradingScale: false,
            issueToAnyone: true,
        });
    });

    it('шкалу змінює викладач курсу чи адміністратор', () => {
        expect(courseAbilities({ my_role: 'teacher' }, user()).manageGradingScale).toBe(true);
        expect(courseAbilities({ my_role: null }, user(['courses.members.manage'])).manageGradingScale).toBe(true);
        expect(courseAbilities({ my_role: 'assistant', my_group_ids: [3] }, user()).gradebook).toBe(true);
    });

    it('асистент, обмежений групами, не бачить індивідуальних учнів', () => {
        const abilities = courseAbilities({ my_role: 'assistant', my_group_ids: [3] }, user());

        expect(abilities.viewStudents).toBe(true);
        expect(abilities.viewIndividuals).toBe(false);
        expect(abilities.manageAssignments).toBe(true);
        expect(abilities.issueToAnyone).toBe(false);
        expect(abilities.review).toBe(true);
    });

    it('учень лише дивиться', () => {
        expect(Object.values(courseAbilities({ my_role: 'student' }, user())).some(Boolean)).toBe(false);
    });

    it('адміністратор без ролі в курсі діє через глобальні права, але нотаток викладача не бачить', () => {
        const admin = user([
            'courses.update',
            'courses.archive',
            'courses.delete',
            'topics.manage',
            'courses.members.manage',
        ]);
        const { manageNotes, ...rest } = courseAbilities({ my_role: null }, admin);

        expect(Object.values(rest).every(Boolean)).toBe(true);
        expect(manageNotes).toBe(false);
    });
});
