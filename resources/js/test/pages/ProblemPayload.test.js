import { describe, expect, it } from 'vite-plus/test';
import {
    addTag,
    EMPTY_PROBLEM_FORM,
    formToPayload,
    problemToForm,
    removeMatchingOption,
    removeOption,
} from '@/pages/Problems/partials/problemPayload';

const formWith = (answerType, answer, overrides = {}) => {
    const form = structuredClone(EMPTY_PROBLEM_FORM);

    form.statement = 'Умова';
    form.answer_type = answerType;
    form.answers[answerType] = answer;

    return { ...form, ...overrides };
};

describe('formToPayload', () => {
    it('число: обрізає пробіли, порожня похибка — нуль', () => {
        expect(formToPayload(formWith('number', { value: ' 3/4 ', tolerance: '' })).answer_spec).toEqual({
            value: '3/4',
            tolerance: 0,
        });
        expect(formToPayload(formWith('number', { value: '0,75', tolerance: '0,01' })).answer_spec).toEqual({
            value: '0,75',
            tolerance: '0,01',
        });
    });

    it('вираз, вибір, кілька варіантів, текст і файл', () => {
        expect(formToPayload(formWith('expression', { value: ' \\sqrt{2} ' })).answer_spec).toEqual({
            value: '\\sqrt{2}',
        });
        expect(formToPayload(formWith('choice', { options: ['1', '2'], correct: 1 })).answer_spec).toEqual({
            options: ['1', '2'],
            correct: 1,
        });
        expect(
            formToPayload(formWith('multi_choice', { options: ['a', 'b', 'c'], correct: [0, 2] })).answer_spec,
        ).toEqual({
            options: ['a', 'b', 'c'],
            correct: [0, 2],
        });
        expect(formToPayload(formWith('text', { sample: '  ' })).answer_spec).toEqual({ sample: null });
        expect(formToPayload(formWith('file', {})).answer_spec).toEqual({});
    });

    it('порожні необовʼязкові поля стають null, числа — числами', () => {
        const payload = formToPayload(
            formWith('file', {}, { title: '  ', solution: '', difficulty: '', default_points: '' }),
        );

        // Порожні бали не стають 1 мовчки — сервер покаже помилку під полем.
        expect(payload).toMatchObject({
            title: null,
            solution: null,
            difficulty: null,
            default_points: null,
            tags: [],
        });
        expect(formToPayload(formWith('file', {}, { difficulty: '4', default_points: '12' }))).toMatchObject({
            difficulty: 4,
            default_points: 12,
        });
    });

    it('надсилає відповідь лише поточного типу', () => {
        const form = formWith('choice', { options: ['так', 'ні'], correct: 0 });

        form.answers.number = { value: '5', tolerance: '' };

        expect(formToPayload(form).answer_spec).toEqual({ options: ['так', 'ні'], correct: 0 });
    });
});

describe('problemToForm', () => {
    it('задача з сервера потрапляє у форму й назад без втрат', () => {
        const problem = {
            title: null,
            subject: 'geometry',
            statement: 'Знайдіть кут',
            solution: null,
            answer_type: 'multi_choice',
            answer_spec: { options: ['30°', '60°', '90°'], correct: [1, 2] },
            default_points: 3,
            difficulty: null,
            tags: ['кути'],
        };

        const form = problemToForm(problem);

        expect(form.title).toBe('');
        expect(form.difficulty).toBe('');
        expect(form.default_points).toBe('3');
        expect(form.answers.multi_choice).toEqual({ options: ['30°', '60°', '90°'], correct: [1, 2] });
        // Відповіді інших типів — порожні заготовки, щоб перемикання типу працювало.
        expect(form.answers.choice.options).toEqual(['', '']);

        expect(formToPayload(form)).toEqual({ ...problem, title: null, solution: null });
    });

    it('похибка 0 не показується в полі', () => {
        const form = problemToForm({
            subject: 'math',
            statement: 'x',
            answer_type: 'number',
            answer_spec: { value: '2', tolerance: 0 },
        });

        expect(form.answers.number).toEqual({ value: '2', tolerance: '' });
    });
});

describe('addTag', () => {
    it('обрізає пробіли, пропускає порожнє й дублі без урахування регістру', () => {
        expect(addTag([], '  рівняння ')).toEqual(['рівняння']);
        expect(addTag(['рівняння'], 'Рівняння')).toEqual(['рівняння']);
        expect(addTag(['рівняння'], '   ')).toEqual(['рівняння']);
    });

    it('не додає понад 10 тегів і вкорочує довгий тег', () => {
        const ten = Array.from({ length: 10 }, (_, index) => `тег ${index}`);

        expect(addTag(ten, 'ще один')).toBe(ten);
        expect(addTag([], 'я'.repeat(40))[0]).toHaveLength(30);
    });
});

describe('removeOption', () => {
    it('один правильний: зсуває позначку після видаленого варіанта', () => {
        expect(removeOption({ options: ['a', 'b', 'c'], correct: 2 }, 0, false)).toEqual({
            options: ['b', 'c'],
            correct: 1,
        });
        expect(removeOption({ options: ['a', 'b', 'c'], correct: 1 }, 1, false)).toEqual({
            options: ['a', 'c'],
            correct: null,
        });
        expect(removeOption({ options: ['a', 'b', 'c'], correct: 0 }, 2, false)).toEqual({
            options: ['a', 'b'],
            correct: 0,
        });
        expect(removeOption({ options: ['a', 'b', 'c'], correct: null }, 0, false)).toEqual({
            options: ['b', 'c'],
            correct: null,
        });
    });

    it('кілька правильних: прибирає видалений і зсуває решту', () => {
        expect(removeOption({ options: ['a', 'b', 'c', 'd'], correct: [0, 1, 3] }, 1, true)).toEqual({
            options: ['a', 'c', 'd'],
            correct: [0, 2],
        });
    });
});

describe('відповідність', () => {
    it('форма ↔ запит', () => {
        const spec = { rows: ['a', 'b'], options: ['1', '2', '3'], correct: [2, 0] };
        const form = problemToForm({ subject: 'math', answer_type: 'matching', answer_spec: spec });

        expect(formToPayload(form).answer_spec).toEqual(spec);
    });

    it('видалений варіант зсуває пари й лишає рядок без пари', () => {
        const answer = { rows: ['a', 'b', 'c'], options: ['1', '2', '3'], correct: [2, 1, 0] };

        expect(removeMatchingOption(answer, 1)).toEqual({
            rows: ['a', 'b', 'c'],
            options: ['1', '3'],
            correct: [1, null, 0],
        });
    });
});
