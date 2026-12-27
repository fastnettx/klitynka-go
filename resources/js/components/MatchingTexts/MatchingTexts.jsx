import { MathText } from '@/components/MathText/MathText';
import { OPTION_LETTERS } from '@/constants/problems';
import './MatchingTexts.css';

/** Умова відповідності: рядки з номерами й варіанти з літерами. */
export function MatchingTexts({ options, rows }) {
    return (
        <div className="matching-texts">
            <ol>
                {rows.map((row, index) => (
                    <li key={index}>
                        <span className="matching-mark">{index + 1}</span>
                        <MathText inline>{row}</MathText>
                    </li>
                ))}
            </ol>
            <ol>
                {options.map((option, index) => (
                    <li key={index}>
                        <span className="matching-mark">{OPTION_LETTERS[index]}</span>
                        <MathText inline>{option}</MathText>
                    </li>
                ))}
            </ol>
        </div>
    );
}

/** Пари «рядок — варіант»: відповідь учня або правильна. Рядок без вибору — «—». */
export function MatchingPairs({ options, value }) {
    return (
        <ol className="matching-pairs">
            {value.map((option, row) => (
                <li key={row}>
                    <span className="matching-mark">
                        {row + 1} — {option === null ? '…' : OPTION_LETTERS[option]}
                    </span>
                    {option === null ? 'без відповіді' : <MathText inline>{options[option] ?? ''}</MathText>}
                </li>
            ))}
        </ol>
    );
}
