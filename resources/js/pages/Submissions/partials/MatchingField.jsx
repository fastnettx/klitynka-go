import { useId } from 'react';
import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { OPTION_LETTERS } from '@/constants/problems';
import { chooseForRow } from './answerState';

/**
 * Відповідність, як на бланку НМТ: рядки 1–3 і варіанти А–Д списками, а під ними —
 * таблиця, де в кожному рядку одна позначка. У рядку — звичайна група радіокнопок,
 * тож з клавіатури працюють стрілки.
 */
export function MatchingField({ disabled, label, onChange, options, rows, value }) {
    const name = useId();

    return (
        <fieldset className="matching-field">
            <legend className="field-label">{label}: доберіть варіант до кожного рядка</legend>
            <MatchingTexts options={options} rows={rows} />

            <table className="matching-table">
                <thead>
                    <tr>
                        <td />
                        {options.map((_, option) => (
                            <th key={option} scope="col">
                                {OPTION_LETTERS[option]}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {rows.map((_, row) => (
                        <tr key={row}>
                            <th scope="row">{row + 1}</th>
                            {options.map((__, option) => (
                                <td key={option}>
                                    <label className="matching-cell">
                                        <input
                                            aria-label={`Рядок ${row + 1}, варіант ${OPTION_LETTERS[option]}`}
                                            checked={value?.[row] === option}
                                            disabled={disabled}
                                            name={`${name}-${row}`}
                                            onChange={() => onChange(chooseForRow(value, rows.length, row, option))}
                                            type="radio"
                                        />
                                    </label>
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </fieldset>
    );
}
