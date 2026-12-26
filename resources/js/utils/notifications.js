import { roleNames } from './authFlow';
import { formatDeadline } from './formatDate';
import { plural } from './plural';

/**
 * Події, про які приходять сповіщення, у порядку профілю. `hint` пояснює,
 * коли саме прийде лист, — щоб людина знала, що вимикає. `for` — кому подія
 * взагалі приходить: `student` — лише учню, `parent` — лише батькам, без
 * позначки — усім, хто вчиться чи навчає.
 */
export const NOTIFICATION_EVENTS = [
    { id: 'assignment_issued', label: 'Нове завдання', hint: 'Викладач видав вам завдання.' },
    { id: 'deadline_soon', label: 'Нагадування про дедлайн', hint: 'За добу до дедлайну, якщо роботу ще не здано.' },
    {
        id: 'submission_returned',
        label: 'Повернуто на доопрацювання',
        hint: 'Викладач повернув роботу, щоб ви її виправили.',
    },
    { id: 'submission_graded', label: 'Роботу оцінено', hint: 'Викладач поставив оцінку за роботу.' },
    { id: 'comment_added', label: 'Нові коментарі', hint: 'Коментар до вашої роботи, а викладачу — коментар учня.' },
    {
        id: 'message_received',
        label: 'Повідомлення в розмовах',
        hint: 'Якщо ви не прочитали повідомлення протягом 15 хвилин.',
    },
    {
        id: 'parent_linked',
        label: 'Привʼязано батьків',
        hint: 'Хтось увів ваш код для батьків — щоб ви помітили чужого.',
        for: 'student',
    },
    {
        id: 'weekly_digest',
        label: 'Тиждень дитини',
        hint: 'Щонеділі о 18:00: нові оцінки, пропущені завдання й найближчі дедлайни.',
        for: 'parent',
    },
];

/**
 * Події, які стосуються людини, — їх і показує профіль. Кожна роль додає свої:
 * батьки — тижневий лист, учень — привʼязку батьків, хто вчиться чи навчає —
 * події здач. Акаунт лише батьків бачить тільки тижневий лист.
 */
export function notificationEventsFor(user) {
    const roles = roleNames(user);
    const onlyParent = roles.length > 0 && roles.every((role) => role === 'parent');

    return NOTIFICATION_EVENTS.filter((event) => {
        if (event.for === 'parent') {
            return roles.includes('parent');
        }

        if (event.for === 'student') {
            return roles.includes('student');
        }

        return !onlyParent;
    });
}

// Заголовок одного сповіщення в стрічці: «Новий коментар», а не «Нові коментарі» з профілю.
const EVENT_TITLES = {
    assignment_issued: 'Нове завдання',
    deadline_soon: 'Скоро дедлайн',
    submission_returned: 'Повернуто на доопрацювання',
    submission_graded: 'Роботу оцінено',
    comment_added: 'Новий коментар',
    parent_linked: 'Привʼязано батьків',
    bonus_lesson_earned: 'Учень заробив безкоштовне заняття',
};

/** Налаштування листів з `/me`: подія, якої там немає, — увімкнена. */
export function emailSettingsOf(user) {
    const saved = user?.email_notifications ?? {};

    return Object.fromEntries(NOTIFICATION_EVENTS.map((event) => [event.id, saved[event.id] !== false]));
}

/**
 * Куди веде сповіщення. Учень відкриває свою здачу, викладач чи асистент —
 * екран перевірки цієї здачі. Без здачі — сторінка курсу.
 */
function linkOf(event, data) {
    if (event === 'parent_linked') {
        return '/profile#parents';
    }

    // Викладачу — рейтинг курсу зі списком занять, адміністратору — адмінка.
    if (event === 'bonus_lesson_earned') {
        return data.path ?? null;
    }

    if (data.submission_id) {
        return data.audience === 'staff' ? `/review/${data.submission_id}` : `/submissions/${data.submission_id}`;
    }

    return data.course?.id ? `/courses/${data.course.id}` : null;
}

function detailOf(event, data) {
    const deadline = data.assignment?.due_at ? formatDeadline(data.assignment.due_at) : '';

    switch (event) {
        case 'assignment_issued':
            return deadline ? `Здати до ${deadline}.` : 'Без дедлайну.';
        case 'deadline_soon':
            return deadline ? `Дедлайн ${deadline}, а роботу ще не здано.` : 'Роботу ще не здано.';
        case 'submission_returned':
            return data.attempt
                ? `Відкрито ${ordinal(data.attempt)} спробу — виправте й здайте знову.`
                : 'Виправте й здайте знову.';
        case 'submission_graded':
            return '';
        case 'comment_added':
            return data.author?.name ? `${data.author.name}: ${data.excerpt ?? ''}`.trim() : (data.excerpt ?? '');
        case 'parent_linked':
            return data.parent ? `${data.parent.name} (${data.parent.email}) тепер бачить ваші оцінки й роботи.` : '';
        case 'bonus_lesson_earned':
            return data.student
                ? `${data.student.name} отримує безкоштовне заняття за ${plural(data.stars ?? 0, 'зірку', 'зірки', 'зірок')} у «Цікавих задачах». Після заняття позначте його проведеним.`
                : '';
        default:
            return '';
    }
}

function ordinal(attempt) {
    return { 2: 'другу', 3: 'третю' }[attempt] ?? `${attempt}-у`;
}

/**
 * Що показати в списку: назва події, завдання й курс, подробиці, посилання й
 * оцінка (для «Роботу оцінено»). Назви — знімок на момент події.
 */
export function describeNotification(notification) {
    const data = notification.data ?? {};
    const { event } = notification;

    return {
        title: EVENT_TITLES[event] ?? 'Сповіщення',
        assignment: data.assignment?.title ?? '',
        course: data.course?.title ?? data.course_title ?? '',
        detail: detailOf(event, data),
        link: linkOf(event, data),
        grade:
            event === 'submission_graded'
                ? {
                      grade: data.grade_12 ?? null,
                      percent: data.percent ?? null,
                      score: data.score ?? null,
                      maxScore: data.max_score ?? null,
                  }
                : null,
    };
}

/** «3 непрочитаних» — для скрінрідера поруч із лічильником. */
export function unreadLabel(count) {
    return plural(count, 'непрочитане', 'непрочитані', 'непрочитаних');
}
