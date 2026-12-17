const DAY_MONTH = new Intl.DateTimeFormat('uk-UA', { day: 'numeric', month: 'long' });
const DAY_MONTH_YEAR = new Intl.DateTimeFormat('uk-UA', { day: 'numeric', month: 'long', year: 'numeric' });

/**
 * «12 грудня»; рік додається, лише якщо він не поточний.
 * Приймає Date, ISO-рядок або `YYYY-MM-DD` (тоді — як календарна дата, без зсуву поясу).
 */
export function formatDayMonth(value, now = new Date()) {
    const date = toDate(value);

    if (!date) {
        return '';
    }

    return (date.getFullYear() === now.getFullYear() ? DAY_MONTH : DAY_MONTH_YEAR).format(date);
}

const TIME = new Intl.DateTimeFormat('uk-UA', { hour: '2-digit', minute: '2-digit' });

/** Дедлайн: «12 грудня, 18:00» — дата й час у часовому поясі людини. */
export function formatDeadline(value, now = new Date()) {
    const date = toDate(value);

    if (!date) {
        return '';
    }

    return `${formatDayMonth(date, now)}, ${TIME.format(date)}`;
}

/**
 * Коли сталася подія: «сьогодні, 14:05», «вчора, 09:30», далі — «3 грудня, 18:00».
 */
export function formatMoment(value, now = new Date()) {
    const date = toDate(value);

    if (!date) {
        return '';
    }

    const days = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);

    if (days === 0) {
        return `сьогодні, ${TIME.format(date)}`;
    }

    if (days === 1) {
        return `вчора, ${TIME.format(date)}`;
    }

    return formatDeadline(date, now);
}

function startOfDay(date) {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
}

function toDate(value) {
    if (value instanceof Date) {
        return Number.isNaN(value.getTime()) ? null : value;
    }

    if (typeof value !== 'string' || value === '') {
        return null;
    }

    const plainDate = value.match(/^(\d{4})-(\d{2})-(\d{2})$/);
    const date = plainDate
        ? new Date(Number(plainDate[1]), Number(plainDate[2]) - 1, Number(plainDate[3]))
        : new Date(value);

    return Number.isNaN(date.getTime()) ? null : date;
}
