/** За скільки секунд до кінця попереджаємо. */
export const WARNING_SECONDS = 5 * 60;

/** `3725` → «62:05». */
export function formatLeft(seconds) {
    const safe = Math.max(0, seconds);

    return `${Math.floor(safe / 60)}:${String(safe % 60).padStart(2, '0')}`;
}
