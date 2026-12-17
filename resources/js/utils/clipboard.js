/**
 * Копіює текст у буфер. Повертає false, якщо браузер не дав доступу
 * (наприклад, сторінка відкрита не через https) — тоді код показано на
 * екрані, і його можна переписати.
 */
export async function copyText(text) {
    try {
        await navigator.clipboard.writeText(text);

        return true;
    } catch {
        return false;
    }
}
