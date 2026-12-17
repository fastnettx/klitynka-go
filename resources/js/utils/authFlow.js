/**
 * Де зараз людина у шляху «зареєструвався → обрав роль → працює». Чиста
 * логіка без React: від неї залежить, куди вести після входу і які екрани
 * пускати, тож вона покрита тестами окремо.
 *
 * Права тут — для зручності інтерфейсу (сховати недоступне). Справжня
 * перевірка завжди на бекенді.
 */

export const ROLE = {
    admin: 'admin',
    teacher: 'teacher',
    student: 'student',
    parent: 'parent',
};

export const STAGE = {
    guest: 'guest',
    onboarding: 'onboarding',
    applicationPending: 'application-pending',
    applicationRejected: 'application-rejected',
    ready: 'ready',
};

export function roleNames(user) {
    return (user?.roles ?? []).map((role) => (typeof role === 'string' ? role : role.name));
}

export function hasRole(user, role) {
    return roleNames(user).includes(role);
}

export function can(user, permission) {
    return (user?.all_permissions ?? []).includes(permission);
}

export function isTeacherOrAdmin(user) {
    return hasRole(user, ROLE.teacher) || hasRole(user, ROLE.admin);
}

/**
 * Роль є — людина працює. Ролі немає — або чекає на рішення щодо заявки
 * викладача, або ще (чи знову, після скасованої заявки) обирає, хто вона.
 */
export function accountStage(user) {
    if (!user) {
        return STAGE.guest;
    }

    if (roleNames(user).some((role) => Object.values(ROLE).includes(role))) {
        return STAGE.ready;
    }

    switch (user.teacher_application?.status) {
        case 'pending':
            return STAGE.applicationPending;
        case 'rejected':
            return STAGE.applicationRejected;
        default:
            return STAGE.onboarding;
    }
}

/** Перший екран після входу. */
export function homePathFor(user) {
    switch (accountStage(user)) {
        case STAGE.guest:
            return '/login';
        case STAGE.onboarding:
            return '/onboarding';
        case STAGE.applicationPending:
        case STAGE.applicationRejected:
            return '/application';
        default:
            // Викладач — на головну з чергою перевірки. Викладач, який водночас учень,
            // бачить на /dashboard кабінет учня, тому він, як і адміністратор, — до курсів.
            if (hasRole(user, ROLE.teacher) && !hasRole(user, ROLE.student)) {
                return '/dashboard';
            }

            return isTeacherOrAdmin(user) ? '/courses' : '/dashboard';
    }
}

/** Відхилений заявник може подати нову заявку, коли мине пауза. */
export function canReapply(application, now = new Date()) {
    if (!application || application.status !== 'rejected') {
        return true;
    }

    if (!application.reapply_available_at) {
        return true;
    }

    return new Date(application.reapply_available_at) <= now;
}
