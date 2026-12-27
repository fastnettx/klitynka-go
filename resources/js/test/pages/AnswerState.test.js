import { describe, expect, it } from 'vite-plus/test';
import {
    chooseForRow,
    isAnswered,
    optionLetters,
    toggleOption,
    unansweredNumbers,
} from '@/pages/Submissions/partials/answerState';

const problem = (answer_type, problem_id = 1) => ({ answer_type, problem_id });

describe('isAnswered', () => {
    it('порожнє значення — без відповіді', () => {
        expect(isAnswered(problem('number'), '')).toBe(false);
        expect(isAnswered(problem('number'), '   ')).toBe(false);
        expect(isAnswered(problem('number'), null)).toBe(false);
        expect(isAnswered(problem('multi_choice'), [])).toBe(false);
    });

    it('нуль і перший варіант — це відповідь', () => {
        expect(isAnswered(problem('number'), '0')).toBe(true);
        expect(isAnswered(problem('choice'), 0)).toBe(true);
        expect(isAnswered(problem('multi_choice'), [0])).toBe(true);
    });

    it('задачу «файл» розвʼязують фото, розгорнуту — текстом або фото', () => {
        expect(isAnswered(problem('file'), null, [])).toBe(false);
        expect(isAnswered(problem('file'), null, [{ id: 1 }])).toBe(true);
        expect(isAnswered(problem('text'), null, [{ id: 1 }])).toBe(true);
        // Фото ходу розвʼязку не замінює числа: число перевіряється автоматично.
        expect(isAnswered(problem('number'), null, [{ id: 1 }])).toBe(false);
    });
});

describe('unansweredNumbers', () => {
    it('повертає номери задач без відповіді', () => {
        const problems = [problem('number', 10), problem('choice', 11), problem('file', 12), problem('text', 13)];

        expect(unansweredNumbers(problems, { 10: '3/4', 11: null, 13: '' }, { 12: [{ id: 1 }] })).toEqual([2, 4]);
    });
});

describe('toggleOption', () => {
    it('додає й прибирає варіант, тримаючи порядок', () => {
        expect(toggleOption(null, 2)).toEqual([2]);
        expect(toggleOption([2], 0)).toEqual([0, 2]);
        expect(toggleOption([0, 2], 2)).toEqual([0]);
    });
});

describe('optionLetters', () => {
    it('показує вибір літерами', () => {
        expect(optionLetters(1)).toBe('Б');
        expect(optionLetters([0, 2])).toBe('А, В');
        expect(optionLetters(null)).toBe('');
    });
});

describe('відповідність', () => {
    it('відповідь є, лише коли обрано всі рядки', () => {
        expect(isAnswered(problem('matching'), null)).toBe(false);
        expect(isAnswered(problem('matching'), [0, null, 2])).toBe(false);
        expect(isAnswered(problem('matching'), [0, 1, 2])).toBe(true);
    });

    it('вибір у рядку не чіпає інших рядків', () => {
        expect(chooseForRow(null, 3, 1, 0)).toEqual([null, 0, null]);
        expect(chooseForRow([4, 0, null], 3, 1, 2)).toEqual([4, 2, null]);
    });

    it('пʼятий варіант — Д, як на бланку НМТ', () => {
        expect(optionLetters(4)).toBe('Д');
    });
});
