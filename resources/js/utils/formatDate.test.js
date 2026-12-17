import { describe, expect, it } from 'vite-plus/test';
import { formatDayMonth, formatDeadline, formatMoment } from './formatDate';

describe('formatDayMonth', () => {
    const now = new Date(2026, 11, 5);

    it('поточний рік — без року', () => {
        expect(formatDayMonth('2026-12-12', now)).toBe('12 грудня');
    });

    it('інший рік — з роком', () => {
        expect(formatDayMonth('2027-01-03', now)).toBe('3 січня 2027 р.');
    });

    it('порожнє чи зламане — порожній рядок', () => {
        expect(formatDayMonth(null, now)).toBe('');
        expect(formatDayMonth('not a date', now)).toBe('');
    });
});

describe('formatDeadline', () => {
    const now = new Date(2026, 11, 5);

    it('дата й час у місцевому поясі', () => {
        expect(formatDeadline(new Date(2026, 11, 12, 18, 0), now)).toBe('12 грудня, 18:00');
    });

    it('без дедлайну — порожній рядок', () => {
        expect(formatDeadline(null, now)).toBe('');
    });
});

describe('formatMoment', () => {
    const now = new Date(2026, 11, 7, 10, 0);

    it('сьогодні й вчора — словом, раніше — датою', () => {
        expect(formatMoment(new Date(2026, 11, 7, 8, 5), now)).toBe('сьогодні, 08:05');
        expect(formatMoment(new Date(2026, 11, 6, 23, 59), now)).toBe('вчора, 23:59');
        expect(formatMoment(new Date(2026, 11, 3, 18, 0), now)).toBe('3 грудня, 18:00');
    });

    it('порожнє — порожній рядок', () => {
        expect(formatMoment(null, now)).toBe('');
    });
});
