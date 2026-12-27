import { describe, expect, it } from 'vite-plus/test';
import { competitiveScore, parseScore } from './competitiveScore';

// Рядки додатка 10 Порядку прийому 2026 року.
const electives = { foreign: 0.3, biology: 0.2, physics: 0.4, chemistry: 0.3, literature: 0.2, geography: 0.2 };
const maths = { ukrainian: 0.3, math: 0.5, history: 0.2, electives, creative: 0 };
const design = {
    ukrainian: 0.25,
    math: 0.2,
    history: 0.2,
    electives: { foreign: 0.2, biology: 0.2, physics: 0.2, chemistry: 0.2, literature: 0.2, geography: 0.2 },
    creative: 0.7,
};
const scores = { ukrainian: 160, math: 180, history: 150, elective: 170 };

describe('competitiveScore', () => {
    it('предмет із найбільшим коефіцієнтом: звичайне середнє зважене', () => {
        // (48 + 90 + 30 + 68) / (1 + 0,4) = 236 / 1,4
        expect(competitiveScore({ specialty: maths, elective: 'physics', scores })).toEqual({
            average: 168.571,
            total: 168.571,
        });
    });

    it('інший предмет на вибір: у знаменнику середнє К4 і К4макс', () => {
        // (168 + 0,2·170) / (1 + (0,4 + 0,2)/2) = 202 / 1,3
        expect(competitiveScore({ specialty: maths, elective: 'biology', scores }).total).toBe(155.385);
    });

    it('додаткові бали додаються до множення на галузевий коефіцієнт', () => {
        // (168,5714… + 10) · 1,02
        const result = competitiveScore({ specialty: maths, elective: 'physics', scores, courses: 10, factor: 1.02 });

        expect(result).toEqual({ average: 168.571, total: 182.143 });
    });

    it('творчий конкурс входить у чисельник і знаменник, без нього бала немає', () => {
        // (40 + 36 + 30 + 34 + 0,7·190) / (0,65 + 0,2 + 0,7) = 273 / 1,55
        const withCreative = { ...scores, creative: 190 };

        expect(competitiveScore({ specialty: design, elective: 'foreign', scores: withCreative }).total).toBe(176.129);
        expect(competitiveScore({ specialty: design, elective: 'foreign', scores })).toBeNull();
    });

    it('результат не більший за 200 і не менший за 100', () => {
        const all = (value) => ({ ukrainian: value, math: value, history: value, elective: value });
        const count = (value, elective, factor) =>
            competitiveScore({ specialty: maths, elective, scores: all(value), factor }).total;

        expect(count(200, 'physics', 1.02)).toBe(200);
        expect(count(100, 'biology', 1)).toBe(100);
    });

    it('без усіх балів або з балом поза шкалою не рахує', () => {
        expect(
            competitiveScore({ specialty: maths, elective: 'physics', scores: { ...scores, math: null } }),
        ).toBeNull();
        expect(competitiveScore({ specialty: maths, elective: 'physics', scores: { ...scores, math: 99 } })).toBeNull();
        expect(competitiveScore({ specialty: maths, elective: 'physics', scores, courses: 16 })).toBeNull();
    });
});

describe('parseScore', () => {
    it('розуміє кому й відкидає не числа', () => {
        expect(parseScore(' 175,5 ')).toBe(175.5);
        expect(parseScore('')).toBeNull();
        expect(parseScore('1e2')).toBeNull();
        expect(parseScore('-5')).toBeNull();
    });
});
