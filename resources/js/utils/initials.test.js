import { describe, expect, it } from 'vite-plus/test';
import { initialsOf } from './initials';

describe('initialsOf', () => {
    it('бере перші літери двох слів', () => {
        expect(initialsOf('Олена Коваль')).toBe('ОК');
        expect(initialsOf('  наталія   петрівна  ')).toBe('НП');
    });

    it('одне слово — одна літера', () => {
        expect(initialsOf('Максим')).toBe('М');
    });

    it('без імені — знак питання', () => {
        expect(initialsOf('')).toBe('?');
        expect(initialsOf(null)).toBe('?');
    });
});
