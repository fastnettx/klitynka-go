import { MatchingPairs } from '@/components/MatchingTexts/MatchingTexts';
import { MathText } from '@/components/MathText/MathText';
import { formatNumber, OPTION_LETTERS } from '@/constants/problems';

/** Відповідь учня для читання — так, як він її дав. */
export function AnswerDisplay({ problem, value }) {
    const isEmpty =
        value === null || value === undefined || value === '' || (Array.isArray(value) && value.length === 0);

    if (problem.answer_type === 'file') {
        return null;
    }

    if (isEmpty) {
        return <p className="answer-display is-empty">Без відповіді</p>;
    }

    switch (problem.answer_type) {
        case 'number':
            return <p className="answer-display">{formatNumber(value)}</p>;
        case 'expression':
            return (
                <p className="answer-display">
                    <MathText inline>{`$${value}$`}</MathText>
                </p>
            );
        case 'matching':
            return <MatchingPairs options={problem.options ?? []} value={value} />;
        case 'choice':
        case 'multi_choice':
            return (
                <ul className="answer-display answer-display-options">
                    {(Array.isArray(value) ? value : [value]).map((index) => (
                        <li key={index}>
                            <span className="answer-option-letter">{OPTION_LETTERS[index]}</span>
                            <MathText inline>{problem.options?.[index] ?? ''}</MathText>
                        </li>
                    ))}
                </ul>
            );
        default:
            return <MathText className="answer-display">{String(value)}</MathText>;
    }
}
