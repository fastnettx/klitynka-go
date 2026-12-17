/**
 * Пункти меню за ролями зі shared props `auth` (`{ roles, permissions }`).
 * Ролей може бути кілька (викладач, який водночас учень), тож меню — їхнє
 * обʼєднання. Меню не показує того, що сервер однаково заборонить; сама
 * перевірка — на бекенді. `badge` — лічильник поруч із назвою.
 */

const has = (auth, role) => (auth?.roles ?? []).includes(role);
const can = (auth, permission) => (auth?.permissions ?? []).includes(permission);
const isTeacherOrAdmin = (auth) => has(auth, 'teacher') || has(auth, 'admin');

export function navItemsFor(auth, unreadCount = 0) {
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

    // Сповіщення приходять кожній ролі: учню — про завдання, викладачу — коментарі учнів.
    items.push({ to: '/notifications', label: 'Сповіщення', icon: 'bell', badge: unreadCount });
    items.push({ to: '/profile', label: 'Профіль', icon: 'settings' });

    if (can(auth, 'teacher-applications.view')) {
        items.push({ to: '/admin/teacher-applications', label: 'Заявки викладачів', icon: 'users' });
    }

    return items;
}

/** Меню адмінки: лише розділи, на які є право. */
export function adminNavItemsFor(auth) {
    return [
        { to: '/admin/users', label: 'Користувачі', icon: 'users', permission: 'users.view' },
        { to: '/admin/roles', label: 'Ролі', icon: 'settings', permission: 'roles.view' },
        {
            to: '/admin/teacher-applications',
            label: 'Заявки викладачів',
            icon: 'folder',
            permission: 'teacher-applications.view',
        },
        {
            to: '/admin/lesson-requests',
            label: 'Заявки на заняття',
            icon: 'message',
            permission: 'lesson-requests.view',
        },
    ]
        .filter((item) => can(auth, item.permission))
        .map(({ permission: _permission, ...item }) => item)
        .concat({ to: '/courses', label: 'До кабінету', icon: 'arrowLeft' });
}
