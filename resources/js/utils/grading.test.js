import { describe, expect, it } from 'vite-plus/test';
import { formatNumber, formatPercent, gradeLevel } from './grading';

describe('gradeLevel', () => {
    it.each([
        [1, 'initial'],
        [3, 'initial'],
        [4, 'medium'],
        [6, 'medium'],
        [7, 'sufficient'],
        [9, 'sufficient'],
        [10, 'high'],
        [12, 'high'],
    ])('оцінка %i — рівень %s', (grade, level) => {
        expect(gradeLevel(grade).id).toBe(level);
    });

    it.each([0, 13, 7.5, null, undefined, 'abc'])('для %s рівня немає', (grade) => {
        expect(gradeLevel(grade)).toBeNull();
    });

    it('приймає оцінку рядком, як її може віддати API', () => {
        expect(gradeLevel('9').label).toBe('достатній');
    });
});

describe('форматування', () => {
    it('дробові числа пише з комою', () => {
        expect(formatNumber(0.75)).toBe('0,75');
        expect(formatNumber(14)).toBe('14');
    });

    it('відсоток округлює до цілого', () => {
        expect(formatPercent(77.8)).toBe('78%');
    });
});
