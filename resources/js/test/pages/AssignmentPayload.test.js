import { describe, expect, it } from 'vite-plus/test';
import {
    assignmentToForm,
    emptyAssignmentForm,
    formToPayload,
    fromLocalInput,
    recipientsText,
    toLocalInput,
    totalPoints,
} from '@/pages/Assignments/partials/assignmentPayload';

const problem = { id: 7, title: 'Сума дробів', answer_type: 'number' };

describe('assignmentPayload', () => {
    it('нове завдання для теми й групи підставляє їх у форму', () => {
        const form = emptyAssignmentForm({ topicId: 4, groupId: '9' });

        expect(form.topic_id).toBe('4');
        expect(form.targets).toEqual({ course: false, group_ids: [9], student_ids: [] });
    });

    it('форма → тіло запиту: числа, порожні поля, порядок задач', () => {
        const form = {
            ...emptyAssignmentForm(),
            title: '  Дроби  ',
            instructions: '   ',
            topic_id: '3',
            attempts_limit: '2',
            items: [
                { problem_id: 7, points: '3', problem },
                { problem_id: 5, points: '1', problem },
            ],
            targets: { course: false, group_ids: [2], student_ids: [11] },
        };

        expect(formToPayload(form)).toEqual({
            title: 'Дроби',
            instructions: null,
            topic_id: 3,
            kind: 'homework',
            due_at: null,
            allow_late: false,
            attempts_limit: 2,
            show_answers_after: 'after_grade',
            problems: [
                { problem_id: 7, points: 3 },
                { problem_id: 5, points: 1 },
            ],
            targets: { course: false, group_ids: [2], student_ids: [11] },
        });
    });

    it('неправильні бали йдуть на сервер як є, щоб помилка стала під полем', () => {
        const form = { ...emptyAssignmentForm(), items: [{ problem_id: 7, points: '', problem }] };

        expect(formToPayload(form).problems).toEqual([{ problem_id: 7, points: '' }]);
    });

    it('весь курс не надсилає окремих груп і учнів', () => {
        const form = { ...emptyAssignmentForm(), targets: { course: true, group_ids: [2], student_ids: [5] } };

        expect(formToPayload(form).targets).toEqual({ course: true, group_ids: [], student_ids: [] });
    });

    it('завдання з сервера → форма', () => {
        const form = assignmentToForm({
            title: 'Дроби',
            instructions: null,
            topic_id: null,
            kind: 'test',
            due_at: null,
            allow_late: true,
            attempts_limit: 3,
            show_answers_after: 'never',
            problems: [{ problem_id: 7, points: 4, problem }],
            targets: { course: false, group_ids: [1], student_ids: [] },
        });

        expect(form).toMatchObject({
            title: 'Дроби',
            instructions: '',
            topic_id: '',
            kind: 'test',
            due_at: '',
            allow_late: true,
            attempts_limit: '3',
            items: [{ problem_id: 7, points: '4', problem }],
            targets: { course: false, group_ids: [1], student_ids: [] },
        });
    });

    it('дедлайн переходить між полем і сервером без зсуву часу', () => {
        const local = '2026-12-10T18:30';

        expect(toLocalInput(fromLocalInput(local))).toBe(local);
        expect(fromLocalInput('')).toBeNull();
        expect(toLocalInput(null)).toBe('');
    });

    it('сума балів не рахує порожніх і дробових значень', () => {
        expect(totalPoints([{ points: '3' }, { points: '' }, { points: '2' }, { points: '1.5' }])).toBe(5);
    });

    it('підсумок отримувачів', () => {
        expect(recipientsText({ students: 12, groups: 2, individuals: 3 })).toBe(
            'Отримають 12 учнів: 9 у 2 групах і 3 індивідуальних',
        );
        expect(recipientsText({ students: 21, groups: 1, individuals: 0 })).toBe('Отримає 21 учень у 1 групі');
        expect(recipientsText({ students: 2, groups: 0, individuals: 2 })).toBe('Отримають 2 індивідуальні учні');
        expect(recipientsText({ students: 0, groups: 1, individuals: 0 })).toMatch(/немає жодного учня/);
        expect(recipientsText({ students: 3, groups: 1, individuals: 1 }, { issued: true })).toBe(
            'Отримувачі зараз — 3 учні: 2 у 1 групі і 1 індивідуальний',
        );
    });
});
