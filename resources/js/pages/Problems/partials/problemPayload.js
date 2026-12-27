import { PROBLEM_LIMITS } from '@/constants/problems';

/**
 * Форма задачі ↔ тіло запиту. Відповідь у формі зберігається для всіх типів
 * одразу: перемкнувся з «Вибору» на «Число» й назад — варіанти не зникли.
 */
export const EMPTY_PROBLEM_FORM = {
    title: '',
    subject: 'algebra',
    statement: '',
    solution: '',
    answer_type: 'number',
    default_points: '1',
    difficulty: '',
    tags: [],
    answers: {
        number: { value: '', tolerance: '' },
        expression: { value: '' },
        choice: { options: ['', ''], correct: null },
        multi_choice: { options: ['', ''], correct: [] },
        matching: { rows: ['', '', ''], options: ['', '', '', '', ''], correct: [null, null, null] },
        text: { sample: '' },
        file: {},
    },
};

export const PROBLEM_FIELDS = [
    'title',
    'subject',
    'statement',
    'solution',
    'answer_type',
    'default_points',
    'difficulty',
    'tags',
    'answer_spec.value',
    'answer_spec.tolerance',
    'answer_spec.options',
    'answer_spec.correct',
    'answer_spec.rows',
    'answer_spec.sample',
];

export function problemToForm(problem) {
    const form = structuredClone(EMPTY_PROBLEM_FORM);
    const spec = problem.answer_spec ?? {};

    form.title = problem.title ?? '';
    form.subject = problem.subject;
    form.statement = problem.statement ?? '';
    form.solution = problem.solution ?? '';
    form.answer_type = problem.answer_type;
    form.default_points = String(problem.default_points ?? 1);
    form.difficulty = problem.difficulty ? String(problem.difficulty) : '';
    form.tags = [...(problem.tags ?? [])];

    switch (problem.answer_type) {
        case 'number':
            form.answers.number = { value: spec.value ?? '', tolerance: spec.tolerance ? String(spec.tolerance) : '' };
            break;
        case 'expression':
            form.answers.expression = { value: spec.value ?? '' };
            break;
        case 'choice':
            form.answers.choice = { options: [...(spec.options ?? ['', ''])], correct: spec.correct ?? null };
            break;
        case 'multi_choice':
            form.answers.multi_choice = {
                options: [...(spec.options ?? ['', ''])],
                correct: [...(spec.correct ?? [])],
            };
            break;
        case 'matching':
            form.answers.matching = {
                rows: [...(spec.rows ?? ['', ''])],
                options: [...(spec.options ?? ['', ''])],
                correct: [...(spec.correct ?? [null, null])],
            };
            break;
        case 'text':
            form.answers.text = { sample: spec.sample ?? '' };
            break;
        default:
            break;
    }

    return form;
}

function answerSpec(form) {
    const answer = form.answers[form.answer_type];

    switch (form.answer_type) {
        case 'number':
            return { value: answer.value.trim(), tolerance: answer.tolerance.trim() || 0 };
        case 'expression':
            return { value: answer.value.trim() };
        case 'choice':
            return { options: answer.options, correct: answer.correct };
        case 'multi_choice':
            return { options: answer.options, correct: answer.correct };
        case 'matching':
            return { rows: answer.rows, options: answer.options, correct: answer.correct };
        case 'text':
            return { sample: answer.sample.trim() || null };
        default:
            return {};
    }
}

export function formToPayload(form) {
    return {
        title: form.title.trim() || null,
        subject: form.subject,
        statement: form.statement,
        solution: form.solution.trim() || null,
        answer_type: form.answer_type,
        answer_spec: answerSpec(form),
        // Порожнє чи нуль не підміняємо на 1 мовчки: сервер покаже помилку під полем.
        default_points: form.default_points === '' ? null : Number(form.default_points),
        difficulty: form.difficulty ? Number(form.difficulty) : null,
        tags: form.tags,
    };
}

/**
 * Тег із поля вводу: обрізаний, без дубля (регістр не важить), не понад ліміт.
 * Повертає новий список або той самий, якщо додавати нічого.
 */
export function addTag(tags, input) {
    const tag = input.trim().slice(0, PROBLEM_LIMITS.tagLength);

    if (tag === '' || tags.length >= PROBLEM_LIMITS.tags) {
        return tags;
    }

    if (tags.some((existing) => existing.toLocaleLowerCase('uk') === tag.toLocaleLowerCase('uk'))) {
        return tags;
    }

    return [...tags, tag];
}

/** Варіант видалено: правильні відповіді після нього зсуваються на одну позицію. */
export function removeOption(answer, index, multiple) {
    const options = answer.options.filter((_, current) => current !== index);
    const shift = (correct) => (correct > index ? correct - 1 : correct);

    if (multiple) {
        return { options, correct: answer.correct.filter((correct) => correct !== index).map(shift) };
    }

    return {
        options,
        correct: answer.correct === index ? null : answer.correct === null ? null : shift(answer.correct),
    };
}

/** Відповідність: варіант видалено — рядки, що на нього вказували, лишаються без пари. */
export function removeMatchingOption(answer, index) {
    return {
        ...answer,
        options: answer.options.filter((_, current) => current !== index),
        correct: answer.correct.map((correct) =>
            correct === null || correct === index ? null : correct > index ? correct - 1 : correct,
        ),
    };
}
