/**
 * Перевірка на екрані до збереження — та сама, що на сервері: вища оцінка має
 * вищий поріг, 1 — від нуля. Повертає текст помилки або null.
 */
export function scaleError(rows) {
    for (const row of rows) {
        if (!/^\d{1,3}$/.test(String(row.min).trim()) || Number(row.min) > 100) {
            return `Поріг для оцінки ${row.grade} — ціле число від 0 до 100.`;
        }
    }

    for (let index = 1; index < rows.length; index++) {
        if (Number(rows[index].min) >= Number(rows[index - 1].min)) {
            return `Поріг оцінки ${rows[index - 1].grade} має бути вищим, ніж для ${rows[index].grade}.`;
        }
    }

    return null;
}
