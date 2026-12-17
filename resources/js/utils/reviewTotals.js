/**
 * Живий підсумок на екрані перевірки — поки викладач міняє бали. Це лише
 * попередній показ: остаточні бали, відсоток і оцінку рахує бекенд, коли
 * викладач натискає «Оцінити», і екран показує вже їх. Правило те саме, що
 * в `GradingScale::gradeFor`: відсоток округлюється до цілого, оцінка — за
 * найвищим порогом, якого він досягає.
 */

/** «1,5» → 1.5; порожньо → null (лишити бал автоперевірки); не число → NaN. */
export function parsePoints(input) {
    if (input === null || input === undefined) {
        return null;
    }

    const text = String(input).trim().replace(',', '.');

    if (text === '') {
        return null;
    }

    return /^\d+(\.\d+)?$/.test(text) ? Number(text) : Number.NaN;
}

/** Бал задачі: викладача, інакше автоперевірки, інакше 0 — і не більше за максимум. */
export function problemScore(problem, input) {
    const teacher = parsePoints(input);
    const value = teacher !== null && !Number.isNaN(teacher) ? teacher : (problem.answer.auto_points ?? 0);

    return Math.min(problem.points, Math.max(0, value));
}

export function gradeFor(percent, scale) {
    const rounded = Math.round(percent);

    return scale.reduce(
        (grade, threshold) => (rounded >= threshold.min && threshold.grade > grade ? threshold.grade : grade),
        1,
    );
}

/**
 * @param problems задачі здачі з `answer.auto_points`, `answer.auto_result`
 * @param inputs введені бали за `problem_id` (рядки)
 * @param scale пороги `[{ grade, min }]`
 */
export function liveTotals(problems, inputs, scale) {
    const maxScore = problems.reduce((sum, problem) => sum + problem.points, 0);
    const score =
        Math.round(
            problems.reduce((sum, problem) => sum + problemScore(problem, inputs[problem.problem_id]), 0) * 100,
        ) / 100;
    const percent = maxScore > 0 ? Math.round((score / maxScore) * 10000) / 100 : 0;
    const unchecked = problems.filter(
        (problem) => problem.answer.auto_result === 'needs_review' && parsePoints(inputs[problem.problem_id]) === null,
    ).length;

    return { grade: gradeFor(percent, scale), maxScore, percent, score, unchecked };
}

/** Помилка в полі балів або null. */
export function pointsError(problem, input) {
    const value = parsePoints(input);

    if (value === null) {
        return null;
    }

    if (Number.isNaN(value)) {
        return 'Введіть число, наприклад 1,5.';
    }

    if (value > problem.points) {
        return `Не більше ${problem.points}.`;
    }

    // Перевіряємо текст, а не число: 1.1 * 100 у плаваючій комі — не рівно 110.
    if (!/^\d+([.,]\d{1,2})?$/.test(String(input).trim())) {
        return 'Не більше двох знаків після коми.';
    }

    return null;
}
