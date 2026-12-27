import { OPTION_LETTERS } from '@/constants/problems';

export const BACK_TO_TODAY = { label: 'До завдань', to: '/dashboard' };

/** Батьки дивляться роботу дитини з кабінету — туди й повертаються. */
export const BACK_TO_CABINET = { label: 'До кабінету', to: '/dashboard' };

/** Вибір варіанта зберігається одразу; набір тексту — після паузи. */
export const IMMEDIATE_TYPES = ['choice', 'multi_choice', 'matching'];

const IN_WORK = ['assigned', 'in_progress'];

/**
 * Статус для показу: незданна робота після дедлайну — «пропущено»; нова
 * спроба після повернення, поки учень над нею працює, — «повернуто».
 */
export function displayStatus(submission) {
    if (submission.is_missed) {
        return 'missing';
    }

    return submission.attempt > 1 && IN_WORK.includes(submission.status) ? 'returned' : submission.status;
}

/** Чи є в задачі відповідь: значення або (для «файлу» й розгорнутої) фото. */
export function isAnswered(problem, value, photos = []) {
    if (problem.answer_type === 'file') {
        return photos.length > 0;
    }

    if (problem.answer_type === 'text' && photos.length > 0) {
        return true;
    }

    // Відповідність готова, коли варіант обрано для кожного рядка.
    if (problem.answer_type === 'matching') {
        return Array.isArray(value) && value.length > 0 && value.every((item) => item !== null);
    }

    if (Array.isArray(value)) {
        return value.length > 0;
    }

    if (typeof value === 'string') {
        return value.trim() !== '';
    }

    return value !== null && value !== undefined;
}

/**
 * Номери задач без відповіді — для підтвердження «Здати».
 *
 * @param problems задачі здачі
 * @param values поточні значення за `problem_id`
 * @param photos фото за `problem_id`
 */
export function unansweredNumbers(problems, values, photos) {
    return problems
        .map((problem, index) =>
            isAnswered(problem, values[problem.problem_id], photos[problem.problem_id]) ? null : index + 1,
        )
        .filter((number) => number !== null);
}

/** Відмічений варіант у множинному виборі: увімкнути або вимкнути, порядок — за номером. */
export function toggleOption(value, index) {
    const current = Array.isArray(value) ? value : [];
    const next = current.includes(index) ? current.filter((item) => item !== index) : [...current, index];

    return next.sort((a, b) => a - b);
}

/** Відповідність: варіант для одного рядка, решта рядків лишаються як були. */
export function chooseForRow(value, rowsCount, row, option) {
    return Array.from({ length: rowsCount }, (_, index) => (index === row ? option : (value?.[index] ?? null)));
}

/** «Б» або «А, В» — вибрані варіанти літерами. */
export function optionLetters(value) {
    const indexes = Array.isArray(value) ? value : value === null || value === undefined ? [] : [value];

    return indexes.map((index) => OPTION_LETTERS[index] ?? String(index + 1)).join(', ');
}
