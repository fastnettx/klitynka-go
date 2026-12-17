/**
 * Українська множина: 1 учень, 2 учні, 5 учнів, 11 учнів, 21 учень.
 */
export function plural(count, one, few, many) {
    const mod10 = count % 10;
    const mod100 = count % 100;

    if (mod10 === 1 && mod100 !== 11) {
        return `${count} ${one}`;
    }

    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) {
        return `${count} ${few}`;
    }

    return `${count} ${many}`;
}
