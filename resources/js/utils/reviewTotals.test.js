import { describe, expect, it } from 'vite-plus/test';
import { gradeFor, liveTotals, parsePoints, pointsError, problemScore } from './reviewTotals';

const SCALE = [
    { grade: 12, min: 96 },
    { grade: 11, min: 90 },
    { grade: 10, min: 84 },
    { grade: 9, min: 76 },
    { grade: 8, min: 68 },
    { grade: 7, min: 60 },
    { grade: 6, min: 52 },
    { grade: 5, min: 44 },
    { grade: 4, min: 36 },
    { grade: 3, min: 26 },
    { grade: 2, min: 16 },
];

const problem = (id, points, autoPoints, autoResult = 'correct') => ({
    problem_id: id,
    points,
    answer: { auto_points: autoPoints, auto_result: autoResult },
});

describe('parsePoints', () => {
    it('reads a comma or a dot and leaves empty as automatic', () => {
        expect(parsePoints('1,5')).toBe(1.5);
        expect(parsePoints(' 2 ')).toBe(2);
        expect(parsePoints('')).toBeNull();
        expect(parsePoints(null)).toBeNull();
        expect(parsePoints('-1')).toBeNaN();
        expect(parsePoints('два')).toBeNaN();
    });
});

describe('problemScore', () => {
    it('prefers the teacher, then the automatic check, and caps at the maximum', () => {
        expect(problemScore(problem(1, 4, 0, 'incorrect'), '1,5')).toBe(1.5);
        expect(problemScore(problem(1, 4, 4), '')).toBe(4);
        expect(problemScore(problem(1, 4, null, 'needs_review'), '')).toBe(0);
        expect(problemScore(problem(1, 4, 0), '9')).toBe(4);
    });
});

describe('gradeFor', () => {
    it('rounds the percent like the backend and takes the highest threshold reached', () => {
        expect(gradeFor(95.5, SCALE)).toBe(12);
        expect(gradeFor(95.4, SCALE)).toBe(11);
        expect(gradeFor(60, SCALE)).toBe(7);
        expect(gradeFor(0, SCALE)).toBe(1);
    });
});

describe('liveTotals', () => {
    it('sums points into score, percent and grade, and counts unchecked problems', () => {
        const problems = [problem(1, 4, 0, 'incorrect'), problem(2, 6, null, 'needs_review')];

        expect(liveTotals(problems, { 1: '1,5', 2: '4,5' }, SCALE)).toEqual({
            grade: 7,
            maxScore: 10,
            percent: 60,
            score: 6,
            unchecked: 0,
        });
        expect(liveTotals(problems, {}, SCALE).unchecked).toBe(1);
    });
});

describe('pointsError', () => {
    it('explains a wrong value', () => {
        const item = problem(1, 4, 0);

        expect(pointsError(item, '')).toBeNull();
        expect(pointsError(item, '3,5')).toBeNull();
        expect(pointsError(item, '5')).toBe('Не більше 4.');
        expect(pointsError(item, 'abc')).toBe('Введіть число, наприклад 1,5.');
        expect(pointsError(item, '1,255')).toBe('Не більше двох знаків після коми.');
        // У плаваючій комі 1.1 * 100 ≠ 110 — такі бали все одно приймаються.
        expect(pointsError(item, '1,1')).toBeNull();
        expect(pointsError(item, '2.3')).toBeNull();
        expect(pointsError(item, '1,15')).toBeNull();
        expect(pointsError(item, '0,29')).toBeNull();
    });
});
