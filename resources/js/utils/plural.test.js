import { describe, expect, it } from 'vite-plus/test';
import { plural } from './plural';

const students = (count) => plural(count, 'учень', 'учні', 'учнів');

describe('plural', () => {
    it('узгоджує число з іменником', () => {
        expect([0, 1, 2, 4, 5, 11, 12, 14, 21, 22, 25, 111].map(students)).toEqual([
            '0 учнів',
            '1 учень',
            '2 учні',
            '4 учні',
            '5 учнів',
            '11 учнів',
            '12 учнів',
            '14 учнів',
            '21 учень',
            '22 учні',
            '25 учнів',
            '111 учнів',
        ]);
    });
});
