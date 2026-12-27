/**
 * Конкурсний бал вступника на бакалавра за результатами НМТ — формула з пунктів 4 і 7
 * розділу IV Порядку прийому 2026 року:
 *
 *     КБ = (К1·П1 + К2·П2 + К3·П3 + К4·П4 + КТ·ТК) / (К1 + К2 + К3 + (К4макс + К4)/2 + КТ) + ОУ
 *
 * далі КБ множиться на галузевий коефіцієнт (регіональний дорівнює 1), а результат
 * тримається в межах 100–200 з точністю до 0,001. Самі коефіцієнти — дані з адмінки;
 * якщо нового року зміниться формула, міняти треба тут.
 */
export const SCORE_MIN = 100;
export const SCORE_MAX = 200;
export const COURSES_MAX = 15;

const round = (value) => Math.round((value + 1e-9) * 1000) / 1000;

/** Рядок із поля («175», «175,5») → число або null, коли там не число. */
export function parseScore(text) {
    const value = String(text ?? '')
        .trim()
        .replace(',', '.');

    return /^\d+(\.\d+)?$/.test(value) ? Number(value) : null;
}

const within = (value, min, max) => value !== null && value >= min && value <= max;

/**
 * `scores` — { ukrainian, math, history, elective, creative }, `courses` — ОУ,
 * `factor` — ГК (1, якщо не застосовується). Поки якогось бала бракує — null.
 */
export function competitiveScore({ courses = 0, elective, factor = 1, scores, specialty }) {
    const k4 = specialty.electives[elective];
    const k4max = Math.max(...Object.values(specialty.electives));
    const parts = [
        [specialty.ukrainian, scores.ukrainian],
        [specialty.math, scores.math],
        [specialty.history, scores.history],
        [k4, scores.elective],
    ];

    if (specialty.creative > 0) {
        parts.push([specialty.creative, scores.creative]);
    }
    if (parts.some(([, score]) => !within(score ?? null, SCORE_MIN, SCORE_MAX)) || !within(courses, 0, COURSES_MAX)) {
        return null;
    }

    const sum = parts.reduce((total, [weight, score]) => total + weight * score, 0);
    const weights = specialty.ukrainian + specialty.math + specialty.history + (k4max + k4) / 2 + specialty.creative;
    const average = sum / weights;
    const total = Math.min(Math.max((average + courses) * factor, SCORE_MIN), SCORE_MAX);

    return { average: round(average), total: round(total) };
}
