import { describe, expect, it } from 'vite-plus/test';
import { boardColumns, moveWithinColumn, nextToReview, orderColumn } from './boardOrdering';

const card = (id, status = 'submitted') => ({ id, status });
const ids = (cards) => cards.map((item) => item.id);

describe('orderColumn', () => {
    it('keeps the saved order, skips gone cards and puts new ones last', () => {
        expect(ids(orderColumn([card(1), card(2), card(3), card(4)], [3, 9, 1]))).toEqual([3, 1, 2, 4]);
        expect(ids(orderColumn([card(1), card(2)]))).toEqual([1, 2]);
    });
});

describe('boardColumns', () => {
    it('splits cards by status and orders each column', () => {
        const columns = boardColumns([card(1), card(2, 'graded'), card(3), card(4, 'returned')], { submitted: [3] });

        expect(ids(columns.submitted)).toEqual([3, 1]);
        expect(ids(columns.returned)).toEqual([4]);
        expect(ids(columns.graded)).toEqual([2]);
    });
});

describe('moveWithinColumn', () => {
    const columns = boardColumns([card(1), card(2), card(3), card(4, 'graded')]);

    it('moves a card inside its column', () => {
        expect(moveWithinColumn(columns, 3, 1)).toEqual({ column: 'submitted', ids: [3, 1, 2] });
    });

    it('ignores a drop on another column or on itself', () => {
        expect(moveWithinColumn(columns, 1, 4)).toBeNull();
        expect(moveWithinColumn(columns, 1, 1)).toBeNull();
    });
});

describe('nextToReview', () => {
    const columns = boardColumns([card(1), card(2), card(3)], { submitted: [2, 3, 1] });

    it('takes the next waiting card in queue order', () => {
        expect(nextToReview(columns, 2)?.id).toBe(3);
        expect(nextToReview(columns, 1)?.id).toBe(2);
    });

    it('takes the first waiting card when the current one is already graded', () => {
        expect(nextToReview(columns, 7)?.id).toBe(2);
        expect(nextToReview(boardColumns([card(5)]), 5)).toBeNull();
    });
});
