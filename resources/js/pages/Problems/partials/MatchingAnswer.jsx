import { Button } from '@/components/Button/Button';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { Select } from '@/components/Select/Select';
import { OPTION_LETTERS, PROBLEM_LIMITS } from '@/constants/problems';
import { removeMatchingOption } from './problemPayload';

const replaceAt = (list, index, item) => list.map((current, position) => (position === index ? item : current));
const removeAt = (list, index) => list.filter((_, position) => position !== index);

/** Редактор відповідності: рядки з вірним варіантом і самі варіанти. */
export function MatchingAnswer({ answer, disabled, errors, onChange }) {
    const letters = [
        { value: '', label: '—' },
        ...answer.options.map((_, index) => ({ value: String(index), label: OPTION_LETTERS[index] })),
    ];
    const errorOf = (key) => errors?.[`answer_spec.${key}`];

    return (
        <div className="matching-answer">
            <fieldset className="answer-options">
                <legend>Рядки — вкажіть до кожного правильний варіант</legend>
                <ol className="answer-option-list">
                    {answer.rows.map((row, index) => (
                        <li className="answer-option matching-answer-row" key={index}>
                            <span aria-hidden="true">{index + 1}</span>
                            <Input
                                autoComplete="off"
                                disabled={disabled}
                                hideLabel
                                label={`Рядок ${index + 1}`}
                                onChange={(event) =>
                                    onChange({ ...answer, rows: replaceAt(answer.rows, index, event.target.value) })
                                }
                                placeholder={`Рядок ${index + 1}`}
                                value={row}
                            />
                            <Select
                                disabled={disabled}
                                hideLabel
                                label={`Правильний варіант для рядка ${index + 1}`}
                                onChange={(event) =>
                                    onChange({
                                        ...answer,
                                        correct: replaceAt(
                                            answer.correct,
                                            index,
                                            event.target.value === '' ? null : Number(event.target.value),
                                        ),
                                    })
                                }
                                options={letters}
                                value={answer.correct[index] === null ? '' : String(answer.correct[index])}
                            />
                            <IconButton
                                disabled={disabled || answer.rows.length <= PROBLEM_LIMITS.minRows}
                                icon="trash"
                                label={`Видалити рядок ${index + 1}`}
                                onClick={() =>
                                    onChange({
                                        ...answer,
                                        rows: removeAt(answer.rows, index),
                                        correct: removeAt(answer.correct, index),
                                    })
                                }
                            />
                        </li>
                    ))}
                </ol>
                {errorOf('rows') && <p className="field-error">{errorOf('rows')}</p>}
                {errorOf('correct') && <p className="field-error">{errorOf('correct')}</p>}
                <div className="answer-options-actions">
                    <Button
                        disabled={disabled || answer.rows.length >= PROBLEM_LIMITS.maxRows}
                        icon="plus"
                        onClick={() =>
                            onChange({ ...answer, rows: [...answer.rows, ''], correct: [...answer.correct, null] })
                        }
                        size="sm"
                    >
                        Додати рядок
                    </Button>
                </div>
            </fieldset>

            <fieldset className="answer-options">
                <legend>Варіанти</legend>
                <ol className="answer-option-list">
                    {answer.options.map((option, index) => (
                        <li className="answer-option" key={index}>
                            <span aria-hidden="true">{OPTION_LETTERS[index]}</span>
                            <Input
                                autoComplete="off"
                                disabled={disabled}
                                hideLabel
                                label={`Варіант ${OPTION_LETTERS[index]}`}
                                onChange={(event) =>
                                    onChange({
                                        ...answer,
                                        options: replaceAt(answer.options, index, event.target.value),
                                    })
                                }
                                placeholder={`Варіант ${OPTION_LETTERS[index]}`}
                                value={option}
                            />
                            <IconButton
                                disabled={disabled || answer.options.length <= PROBLEM_LIMITS.minOptions}
                                icon="trash"
                                label={`Видалити варіант ${OPTION_LETTERS[index]}`}
                                onClick={() => onChange(removeMatchingOption(answer, index))}
                            />
                        </li>
                    ))}
                </ol>
                {errorOf('options') && <p className="field-error">{errorOf('options')}</p>}
                <div className="answer-options-actions">
                    <Button
                        disabled={disabled || answer.options.length >= PROBLEM_LIMITS.maxOptions}
                        icon="plus"
                        onClick={() => onChange({ ...answer, options: [...answer.options, ''] })}
                        size="sm"
                    >
                        Додати варіант
                    </Button>
                    <span className="field-hint">Формули — між $…$.</span>
                </div>
            </fieldset>
        </div>
    );
}
