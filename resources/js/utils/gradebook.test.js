import { describe, expect, it } from 'vite-plus/test';
import { averageLabel, gradebookCell } from './gradebook';

const base = {
    attempt: 1,
    grade_12: null,
    is_late: false,
    max_score: null,
    percent: null,
    score: null,
    status: 'assigned',
    submission_id: null,
};

describe('gradebookCell', () => {
    it('shows the grade with points in the hint', () => {
        expect(
            gradebookCell({ ...base, status: 'graded', score: 14, max_score: 18, percent: 77.78, grade_12: 9 }),
        ).toEqual({
            label: 'Оцінка 9 · 14 з 18 балів, 78%',
            marks: [],
            text: '9',
            tone: 'sufficient',
        });
    });

    it('marks late work and rework while keeping the previous grade', () => {
        const cell = gradebookCell({
            ...base,
            status: 'returned',
            attempt: 2,
            score: 2,
            max_score: 10,
            percent: 20,
            grade_12: 2,
            is_late: true,
        });

        expect(cell.text).toBe('2');
        expect(cell.label).toBe('Оцінка 2 · 2 з 10 балів, 20% · на доопрацюванні · здано із запізненням');
        expect(cell.marks).toEqual(['late', 'rework']);
    });

    it('names missed and not issued work in words', () => {
        expect(gradebookCell({ ...base, status: 'missing' })).toMatchObject({ text: 'пропущено', tone: 'missing' });
        expect(gradebookCell(null)).toMatchObject({ label: 'Не видано', tone: 'none' });
    });

    it('shows points without a grade and states without points', () => {
        expect(gradebookCell({ ...base, status: 'returned', attempt: 2, score: 4, max_score: 10 })).toMatchObject({
            text: '4/10',
            label: 'Без оцінки · 4 з 10 балів · на доопрацюванні',
        });
        expect(gradebookCell({ ...base, status: 'submitted' })).toMatchObject({ text: 'здано', tone: 'submitted' });
        expect(gradebookCell({ ...base, status: 'in_progress' })).toMatchObject({ text: 'в роботі' });
    });
});

describe('averageLabel', () => {
    it('explains the summed percent', () => {
        expect(averageLabel({ score: 52.5, max_score: 64, percent: 82.03, grade_12: 9, count: 5 })).toBe(
            'Середня 9 · 52,5 з 64 балів, 82% · завдань: 5',
        );
        expect(averageLabel(null)).toBe('Ще немає оцінених завдань');
    });
});
