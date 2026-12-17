import { formatNumber, formatPercent, gradeLevel } from './grading';

/**
 * Що показати в клітинці журналу. Оцінка 1–12 — у самій клітинці, бали й
 * відсоток — у підказці (`label`), вона ж читається екранним диктором.
 * Колір ніколи не єдиний носій змісту: у клітинці завжди є текст чи значок.
 *
 * Тони: рівень оцінки (`initial`…`high`) або стан здачі.
 */
export function gradebookCell(cell) {
    if (!cell) {
        return { label: 'Не видано', text: '', tone: 'none' };
    }

    const extras = [];

    if (cell.status === 'returned') {
        extras.push('на доопрацюванні');
    }

    if (cell.status === 'submitted' && cell.attempt > 1) {
        extras.push('нова спроба чекає перевірки');
    }

    if (cell.is_late) {
        extras.push('здано із запізненням');
    }

    if (cell.status === 'missing') {
        return { label: 'Пропущено', text: 'пропущено', tone: 'missing' };
    }

    const level = gradeLevel(cell.grade_12);
    const hasScore = cell.score !== null && cell.score !== undefined && cell.max_score;

    if (level) {
        return {
            label: [`Оцінка ${cell.grade_12}`, scoreText(cell), ...extras].filter(Boolean).join(' · '),
            text: String(cell.grade_12),
            tone: level.id,
            marks: marksFor(cell),
        };
    }

    // Повернуто раніше, ніж усі задачі отримали бали: є бали, оцінки немає.
    if (hasScore) {
        return {
            label: ['Без оцінки', scoreText(cell), ...extras].filter(Boolean).join(' · '),
            text: `${formatNumber(cell.score)}/${formatNumber(cell.max_score)}`,
            tone: cell.status,
            marks: marksFor(cell),
        };
    }

    const byStatus = {
        assigned: { label: 'Призначено, ще не розпочато', text: '·' },
        in_progress: { label: 'Учень працює', text: 'в роботі' },
        submitted: { label: 'Здано, чекає перевірки', text: 'здано' },
        returned: { label: 'На доопрацюванні', text: 'доопр.' },
        graded: { label: 'Оцінено', text: '✓' },
    };
    const shown = byStatus[cell.status] ?? { label: cell.status, text: '?' };

    return {
        label: [shown.label, ...extras.filter((extra) => extra !== 'на доопрацюванні')].join(' · '),
        text: shown.text,
        tone: cell.status,
        marks: marksFor(cell),
    };
}

function scoreText(cell) {
    if (cell.score === null || cell.score === undefined || !cell.max_score) {
        return null;
    }

    const percent = cell.percent === null || cell.percent === undefined ? '' : `, ${formatPercent(cell.percent)}`;

    return `${formatNumber(cell.score)} з ${formatNumber(cell.max_score)} балів${percent}`;
}

/** Маленькі позначки в куті клітинки: запізнення й доопрацювання. */
function marksFor(cell) {
    const marks = [];

    if (cell.is_late) {
        marks.push('late');
    }

    if (cell.status === 'returned' || (cell.status === 'submitted' && cell.attempt > 1)) {
        marks.push('rework');
    }

    return marks;
}

/** Підказка до середньої: з чого вона порахована. */
export function averageLabel(average) {
    if (!average) {
        return 'Ще немає оцінених завдань';
    }

    return `Середня ${average.grade_12} · ${formatNumber(average.score)} з ${formatNumber(average.max_score)} балів, ${formatPercent(average.percent)} · завдань: ${average.count}`;
}
