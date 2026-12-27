/** Типи відповіді — як `App\Enums\AnswerType` на бекенді. */
export const ANSWER_TYPES = [
    {
        value: 'number',
        label: 'Число',
        hint: 'Ціле, десятковий дріб, дріб на зразок 3/4 або мішане число 1 1/2. Перевіряється автоматично.',
    },
    { value: 'expression', label: 'Вираз', hint: 'Формула, наприклад 2x+1 або √2. Перевіряється автоматично.' },
    { value: 'choice', label: 'Один варіант', hint: 'Учень обирає одну правильну відповідь зі списку.' },
    { value: 'multi_choice', label: 'Кілька варіантів', hint: 'Учень позначає всі правильні відповіді.' },
    {
        value: 'matching',
        label: 'Відповідність',
        hint: 'Кожному рядку учень добирає варіант — як у НМТ. Бал ділиться порівну між рядками.',
    },
    { value: 'text', label: 'Текст', hint: 'Розгорнута відповідь, перевіряє викладач.' },
    { value: 'file', label: 'Файл', hint: 'Учень завантажує фото розвʼязку, перевіряє викладач.' },
];

export function answerTypeLabel(type) {
    return ANSWER_TYPES.find((item) => item.value === type)?.label ?? type;
}

export const DIFFICULTIES = [
    { value: 1, label: 'Дуже легка' },
    { value: 2, label: 'Легка' },
    { value: 3, label: 'Середня' },
    { value: 4, label: 'Складна' },
    { value: 5, label: 'Дуже складна' },
];

export function difficultyLabel(value) {
    return DIFFICULTIES.find((item) => item.value === Number(value))?.label ?? '';
}

/** Межі — як у валідації бекенду. */
export const PROBLEM_LIMITS = {
    title: 120,
    text: 10000,
    tags: 10,
    tagLength: 30,
    minOptions: 2,
    maxOptions: 8,
    minRows: 2,
    maxRows: 5,
    points: 100,
    figures: 3,
    figureBytes: 5 * 1024 * 1024,
};

export const FIGURE_ACCEPT = 'image/png,image/jpeg,image/webp';

/** Літери варіантів відповіді, як у НМТ і шкільних тестах (без Ґ). Варіантів не більше 8. */
export const OPTION_LETTERS = ['А', 'Б', 'В', 'Г', 'Д', 'Е', 'Є', 'Ж'];

/** 0.75 → «0,75»: у школі дробову частину відділяють комою. */
export function formatNumber(value) {
    return String(value).replace('.', ',');
}

export function problemName(problem) {
    return problem.title || 'Задача без назви';
}
