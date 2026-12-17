import { describe, expect, it } from 'vite-plus/test';
import { scaleError } from './gradingScale';

const standard = [96, 90, 84, 76, 68, 60, 52, 44, 36, 26, 16, 0].map((min, index) => ({
    grade: 12 - index,
    min: String(min),
}));

describe('scaleError', () => {
    it('accepts the standard scale', () => {
        expect(scaleError(standard)).toBeNull();
    });

    it('needs a higher threshold for a higher grade', () => {
        const rows = standard.map((row) => (row.grade === 10 ? { ...row, min: '90' } : row));

        expect(scaleError(rows)).toBe('Поріг оцінки 11 має бути вищим, ніж для 10.');
    });

    it('needs whole numbers from 0 to 100', () => {
        expect(scaleError(standard.map((row) => (row.grade === 12 ? { ...row, min: '101' } : row)))).toBe(
            'Поріг для оцінки 12 — ціле число від 0 до 100.',
        );
        expect(scaleError(standard.map((row) => (row.grade === 5 ? { ...row, min: '44,5' } : row)))).toBe(
            'Поріг для оцінки 5 — ціле число від 0 до 100.',
        );
        expect(scaleError(standard.map((row) => (row.grade === 5 ? { ...row, min: '' } : row)))).toBe(
            'Поріг для оцінки 5 — ціле число від 0 до 100.',
        );
    });
});
