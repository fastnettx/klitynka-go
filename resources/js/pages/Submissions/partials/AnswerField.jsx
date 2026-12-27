import { useId } from 'react';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { Input } from '@/components/Input/Input';
import { MathInput } from '@/components/MathInput/MathInput';
import { MathText } from '@/components/MathText/MathText';
import { Textarea } from '@/components/Textarea/Textarea';
import { OPTION_LETTERS } from '@/constants/problems';
import { toggleOption } from './answerState';
import { MatchingField } from './MatchingField';

function ChoiceOptions({ disabled, legend, onChange, options, value }) {
    const name = useId();

    return (
        <fieldset className="answer-options">
            <legend className="field-label">{legend}</legend>
            {options.map((option, index) => (
                <label className={`answer-option${value === index ? ' is-selected' : ''}`} key={index}>
                    <input
                        checked={value === index}
                        disabled={disabled}
                        name={name}
                        onChange={() => onChange(index)}
                        type="radio"
                    />
                    <span aria-hidden="true" className="answer-option-letter">
                        {OPTION_LETTERS[index]}
                    </span>
                    <MathText inline>{option}</MathText>
                </label>
            ))}
        </fieldset>
    );
}

/**
 * Поле відповіді за типом задачі. Значення одразу йде в `onChange` —
 * зберігає його автозбереження сторінки. Для задачі «файл» поля немає:
 * відповідь — фото. `label` замінює підпис «Відповідь до задачі N» (головоломки).
 */
export function AnswerField({ disabled, label: customLabel, number, onChange, problem, value }) {
    const label = customLabel ?? `Відповідь до задачі ${number}`;

    switch (problem.answer_type) {
        case 'number':
            return (
                <Input
                    autoComplete="off"
                    disabled={disabled}
                    hint="Ціле число, десятковий дріб (2,5), звичайний (5/8) або мішаний (1 1/2). Мінус — для відʼємних."
                    label={label}
                    onChange={(event) => onChange(event.target.value)}
                    value={value ?? ''}
                />
            );
        case 'expression':
            return (
                <MathInput
                    disabled={disabled}
                    hint="Пишіть як у зошиті: дроби, степені й корені — з клавіатури під полем."
                    label={label}
                    onChange={onChange}
                    value={value ?? ''}
                />
            );
        case 'choice':
            return (
                <ChoiceOptions
                    disabled={disabled}
                    legend={`${label}: оберіть один варіант`}
                    onChange={onChange}
                    options={problem.options ?? []}
                    value={value}
                />
            );
        case 'multi_choice':
            return (
                <fieldset className="answer-options">
                    <legend className="field-label">{label}: оберіть усі правильні варіанти</legend>
                    {(problem.options ?? []).map((option, index) => (
                        <Checkbox
                            checked={Array.isArray(value) && value.includes(index)}
                            disabled={disabled}
                            key={index}
                            label={
                                <span className="answer-option-text">
                                    <span aria-hidden="true" className="answer-option-letter">
                                        {OPTION_LETTERS[index]}
                                    </span>
                                    <MathText inline>{option}</MathText>
                                </span>
                            }
                            onChange={() => onChange(toggleOption(value, index))}
                        />
                    ))}
                </fieldset>
            );
        case 'matching':
            return (
                <MatchingField
                    disabled={disabled}
                    label={label}
                    onChange={onChange}
                    options={problem.options ?? []}
                    rows={problem.rows ?? []}
                    value={value}
                />
            );
        case 'text':
            return (
                <Textarea
                    disabled={disabled}
                    hint="Можна додати й фото розвʼязку нижче."
                    label={label}
                    maxLength={5000}
                    onChange={(event) => onChange(event.target.value)}
                    rows={5}
                    value={value ?? ''}
                />
            );
        default:
            return <p className="field-hint">Сфотографуйте розвʼязок і додайте фото нижче.</p>;
    }
}
