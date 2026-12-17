import { can } from './authFlow';

/**
 * Що людина може робити в конкретному курсі. Дві осі, як у `CoursePolicy` на
 * бекенді: глобальне право (адміністратор) або роль у курсі (`my_role`).
 * Це лише для того, щоб не показувати недоступного: перевіряє все одно сервер.
 *
 * Асистент, обмежений групами (`my_group_ids` не порожній), бачить лише свої
 * групи й не бачить індивідуальних учнів.
 */
export function courseAbilities(course, user) {
    const role = course?.my_role ?? null;
    const isTeacher = role === 'teacher';
    const isAssistant = role === 'assistant';
    const isStaff = isTeacher || isAssistant;
    const isLimitedAssistant = isAssistant && (course?.my_group_ids?.length ?? 0) > 0;
    const isAdmin = can(user, 'courses.members.manage');

    return {
        update: isTeacher || can(user, 'courses.update'),
        archive: isTeacher || can(user, 'courses.archive'),
        delete: isTeacher || can(user, 'courses.delete'),
        manageTopics: isStaff || can(user, 'topics.manage'),
        viewMembers: isStaff || isAdmin,
        manageMembers: isTeacher || isAdmin,
        viewStudents: isStaff || isAdmin,
        manageStudents: isTeacher || isAdmin,
        // Нотатки — особисті записи викладача курсу, адміністратор їх не бачить.
        manageNotes: isTeacher,
        viewIndividuals: isTeacher || isAdmin || (isAssistant && !isLimitedAssistant),
        manageAssignments: isStaff || isAdmin,
        // Перевіряє персонал курсу; обмежений асистент — лише своїх учнів (фільтрує сервер).
        review: isStaff || isAdmin,
        // Журнал — той самий персонал; обмежений асистент бачить лише свої групи (фільтрує сервер).
        gradebook: isStaff || isAdmin,
        // Шкалу оцінок курсу змінює викладач курсу чи адміністратор, не асистент.
        manageGradingScale: isTeacher || isAdmin,
        // Обмежений асистент видає лише своїм групам: не всьому курсу й не учням.
        issueToAnyone: isTeacher || isAdmin || (isAssistant && !isLimitedAssistant),
    };
}
