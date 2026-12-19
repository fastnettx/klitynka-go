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

const NUMERIC_DATE = new Intl.DateTimeFormat('uk-UA', { day: '2-digit', month: '2-digit', year: 'numeric' });

/** Таблиці адмінки: «05.12.2026, 10:00» — компактно й однаково в кожному рядку. */
export function formatDateTime(value) {
    const date = toDate(value);

    if (!date) {
        return '';
    }

    return `${NUMERIC_DATE.format(date)}, ${TIME.format(date)}`;
}

/** ISO-рядок → значення `<input type="datetime-local">` («2026-12-05T10:00») у поясі людини. */
export function toDateTimeLocal(value) {
    const date = toDate(value);

    if (!date) {
        return '';
    }

    const pad = (number) => String(number).padStart(2, '0');

    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Значення `datetime-local` → ISO 8601 з поясом; порожнє → null. */
export function fromDateTimeLocal(value) {
    const date = toDate(value);

    return date ? date.toISOString() : null;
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
