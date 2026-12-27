import { plural } from '@/utils/plural';

/**
 * Пункти меню за ролями зі shared props `auth` (`{ roles, permissions }`).
 * Ролей може бути кілька (викладач, який водночас учень), тож меню — їхнє
 * обʼєднання. Меню не показує того, що сервер однаково заборонить; сама
 * перевірка — на бекенді. `badge` — лічильник поруч із назвою.
 */

const has = (auth, role) => (auth?.roles ?? []).includes(role);
const can = (auth, permission) => (auth?.permissions ?? []).includes(permission);
const isTeacherOrAdmin = (auth) => has(auth, 'teacher') || has(auth, 'admin');

export function navItemsFor(
    auth,
    unreadCount = 0,
    adminAccess = false,
    puzzlesEnabled = true,
    messagesUnread = 0,
    { freeLearning = false, nmtEnabled = false, openReviews = false } = {},
) {
    const items = [];

    // Викладач починає з головної: що перевірити й хто не здав. Викладач, який
    // водночас учень, бачить на /dashboard свій кабінет учня — пункт «Сьогодні» нижче.
    if (has(auth, 'teacher') && !has(auth, 'student')) {
        items.push({ to: '/dashboard', label: 'Головна', icon: 'layers' });
    }

    if (isTeacherOrAdmin(auth)) {
        items.push({ to: '/courses', label: 'Курси', icon: 'book' });
    }

    // Банк особистий, тож пункт лише в того, хто може мати задачі.
    if (can(auth, 'problems.create')) {
        items.push({ to: '/problems', label: 'Банк задач', icon: 'sigma' });
    }

    // Учень починає з «Сьогодні» — що зробити; батьки — зі свого кабінету.
    if (has(auth, 'student')) {
        items.push({ to: '/dashboard', label: 'Сьогодні', icon: 'layers' });
        items.push({ to: '/progress', label: 'Прогрес', icon: 'chart' });
    } else if (has(auth, 'parent')) {
        items.push({ to: '/dashboard', label: 'Мій кабінет', icon: 'layers' });
    }

    // Батьки в курси не записуються: їхній доступ — через дитину.
    // Викладач, який водночас учень, уже має пункт «Курси» з тим самим списком.
    if (has(auth, 'student') && !isTeacherOrAdmin(auth)) {
        items.push({ to: '/courses', label: 'Мої курси', icon: 'book' });
    }

    // Відкриті курси, у які учень вступає сам (розділ можна вимкнути в адмінці).
    if (freeLearning && has(auth, 'student')) {
        items.push({ to: '/school', label: 'Шкільна програма', icon: 'folder' });
    }

    // Тести НМТ проходить учень (розділ вмикає адміністратор).
    if (nmtEnabled && has(auth, 'student')) {
        items.push({ to: '/nmt', label: 'НМТ', icon: 'clock' });
    }

    // Спільна черга відкритих курсів — викладачу, який погодився їх перевіряти.
    if (openReviews) {
        items.push({ to: '/open-reviews', label: 'Черга відкритих курсів', icon: 'check' });
    }

    // Головоломки розвʼязує учень; викладач і адміністратор їх переглядають.
    // Розділ можна вимкнути в адмінці — тоді пункту немає ні в кого.
    if (puzzlesEnabled && (has(auth, 'student') || isTeacherOrAdmin(auth))) {
        items.push({ to: '/puzzles', label: 'Цікаві задачі', icon: 'star' });
    }

    // Розмови учня з викладачами курсу; батьки читають розмови дитини.
    if (has(auth, 'student') || has(auth, 'teacher') || has(auth, 'parent')) {
        items.push({ to: '/messages', label: 'Повідомлення', icon: 'message', badge: messagesUnread });
    }

    // Сповіщення приходять кожній ролі: учню — про завдання, викладачу — коментарі учнів.
    items.push({ to: '/notifications', label: 'Сповіщення', icon: 'bell', badge: unreadCount });
    items.push({ to: '/profile', label: 'Профіль', icon: 'settings' });

    // Адмінка — лише тим, кого туди пустить сервер (shared prop `admin_access`).
    if (adminAccess) {
        items.push({ to: '/admin', label: 'Адмінка', icon: 'table' });
    }

    return items;
}

const ADMIN_ICONS = {
    'lesson-requests': 'message',
    'teacher-applications': 'folder',
    users: 'users',
    courses: 'book',
    groups: 'layers',
    'grading-scales': 'chart',
    puzzles: 'star',
    'bonus-lessons': 'trophy',
    'message-reports': 'message',
    'free-learning': 'folder',
    nmt: 'check',
    roles: 'settings',
    permissions: 'check',
};

/**
 * Меню адмінки з props `admin.nav` (`{ key, label, href, badge, group }`): сервер уже
 * лишив тільки дозволені розділи в потрібному порядку. Наприкінці — дорога назад.
 */
export function adminNavItems(nav = []) {
    return nav
        .map((item) => ({
            to: item.href,
            label: item.label,
            icon: ADMIN_ICONS[item.key] ?? 'folder',
            badge: item.badge ?? 0,
            // Лічильник в адмінці — нові заявки, а не непрочитані сповіщення.
            badgeLabel: item.badge ? plural(item.badge, 'нова', 'нові', 'нових') : undefined,
            group: item.group ?? null,
        }))
        .concat({ to: '/dashboard', label: 'До кабінету', icon: 'arrowLeft', group: null });
}
