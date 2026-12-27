import { Icon } from '@/components/Icon/Icon';

const RESULTS = {
    correct: { icon: 'check', label: 'Правильно', tone: 'is-correct' },
    incorrect: { icon: 'close', label: 'Неправильно', tone: 'is-incorrect' },
    partial: { icon: 'check', label: 'Частково правильно', tone: 'is-review' },
    needs_review: { icon: 'eye', label: 'Перевірив викладач', tone: 'is-review' },
};

/** Чи правильна відповідь: іконка й слово, а не лише колір. */
export function AnswerResult({ result }) {
    const view = RESULTS[result];

    if (!view) {
        return null;
    }

    return (
        <p className={`answer-result ${view.tone}`}>
            <Icon name={view.icon} size={16} />
            {view.label}
        </p>
    );
}
