import { useEffect, useRef } from 'react';
import { Button } from '@/components/Button/Button';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { MathInput } from '@/components/MathInput/MathInput';
import { Textarea } from '@/components/Textarea/Textarea';
import { OPTION_LETTERS, PROBLEM_LIMITS } from '@/constants/problems';
import { MatchingAnswer } from './MatchingAnswer';
import { removeOption } from './problemPayload';

const errorOf = (errors, key) => errors?.[`answer_spec.${key}`];

function NumberAnswer({ answer, disabled, errors, onChange }) {
    return (
        <div className="answer-grid">
            <Input
                autoComplete="off"
                disabled={disabled}
                error={errorOf(errors, 'value')}
                hint="Ціле, 0,75 або 3/4."
                label="Правильна відповідь"
                onChange={(event) => onChange({ ...answer, value: event.target.value })}
                value={answer.value}
            />
            <Input
                autoComplete="off"
                disabled={disabled}
                error={errorOf(errors, 'tolerance')}
                hint="Наприклад, 0,01. Порожньо — лише точна відповідь."
                inputMode="decimal"
                label="Допустима похибка"
                onChange={(event) => onChange({ ...answer, tolerance: event.target.value })}
                value={answer.tolerance}
            />
        </div>
    );
}

function OptionsAnswer({ answer, disabled, errors, multiple, onChange }) {
    const listRef = useRef(null);
    const shouldFocusLastRef = useRef(false);
    const isCorrect = (index) => (multiple ? answer.correct.includes(index) : answer.correct === index);

    const toggleCorrect = (index) => {
        if (!multiple) {
            onChange({ ...answer, correct: index });

            return;
        }

        const correct = isCorrect(index)
            ? answer.correct.filter((item) => item !== index)
            : [...answer.correct, index].sort((a, b) => a - b);

        onChange({ ...answer, correct });
    };

    const changeOption = (index, text) =>
        onChange({ ...answer, options: answer.options.map((option, current) => (current === index ? text : option)) });

    // Новий варіант одразу отримує фокус: «Додати» — і можна писати.
    const addOption = () => {
        shouldFocusLastRef.current = true;
        onChange({ ...answer, options: [...answer.options, ''] });
    };

    useEffect(() => {
        if (!shouldFocusLastRef.current) {
            return;
        }

        shouldFocusLastRef.current = false;
        listRef.current?.querySelector('li:last-child input[type="text"]')?.focus();
    }, [answer.options.length]);

    const optionsError = errorOf(errors, 'options');
    const correctError = errorOf(errors, 'correct');

    return (
        <fieldset className="answer-options">
            <legend>{multiple ? 'Варіанти — позначте всі правильні' : 'Варіанти — позначте правильний'}</legend>

            <ol className="answer-option-list" ref={listRef}>
                {answer.options.map((option, index) => {
                    const letter = OPTION_LETTERS[index];

                    return (
                        <li className="answer-option" key={index}>
                            <label className="answer-option-mark">
                                <input
                                    aria-label={`Варіант ${letter} правильний`}
                                    checked={isCorrect(index)}
                                    disabled={disabled}
                                    name="answer-correct"
                                    onChange={() => toggleCorrect(index)}
                                    type={multiple ? 'checkbox' : 'radio'}
                                />
                                <span aria-hidden="true">{letter}</span>
                            </label>
                            <Input
                                autoComplete="off"
                                disabled={disabled}
                                hideLabel
                                label={`Варіант ${letter}`}
                                onChange={(event) => changeOption(index, event.target.value)}
                                placeholder={`Варіант ${letter}`}
                                value={option}
                            />
                            <IconButton
                                disabled={disabled || answer.options.length <= PROBLEM_LIMITS.minOptions}
                                icon="trash"
                                label={`Видалити варіант ${letter}`}
                                onClick={() => onChange(removeOption(answer, index, multiple))}
                            />
                        </li>
                    );
                })}
            </ol>

            {optionsError && <p className="field-error">{optionsError}</p>}
            {correctError && <p className="field-error">{correctError}</p>}

            <div className="answer-options-actions">
                <Button
                    disabled={disabled || answer.options.length >= PROBLEM_LIMITS.maxOptions}
                    icon="plus"
                    onClick={addOption}
                    size="sm"
                >
                    Додати варіант
                </Button>
                <span className="field-hint">Формули у варіантах — між $…$.</span>
            </div>
        </fieldset>
    );
}

/**
 * Правильна відповідь — поле залежить від типу. Кожен тип має власний стан у
 * формі, тож перемикання типу нічого не стирає.
 */
export function AnswerSpecFields({ answer, disabled = false, errors, onChange, type }) {
    switch (type) {
        case 'number':
            return <NumberAnswer answer={answer} disabled={disabled} errors={errors} onChange={onChange} />;
        case 'expression':
            return (
                <MathInput
                    disabled={disabled}
                    error={errorOf(errors, 'value')}
                    hint="Пишіть як у зошиті: / — дріб, ^ — степінь. Зараховується будь-який рівносильний запис, тож для «спростіть» краще тип «Текст»."
                    label="Правильна відповідь"
                    onChange={(value) => onChange({ ...answer, value })}
                    value={answer.value}
                />
            );
        case 'choice':
        case 'multi_choice':
            return (
                <OptionsAnswer
                    answer={answer}
                    disabled={disabled}
                    errors={errors}
                    multiple={type === 'multi_choice'}
                    onChange={onChange}
                />
            );
        case 'matching':
            return <MatchingAnswer answer={answer} disabled={disabled} errors={errors} onChange={onChange} />;
        case 'text':
            return (
                <Textarea
                    disabled={disabled}
                    error={errorOf(errors, 'sample')}
                    hint="Необовʼязково. Бачите лише ви — під час перевірки."
                    label="Зразок відповіді"
                    onChange={(event) => onChange({ ...answer, sample: event.target.value })}
                    rows={3}
                    value={answer.sample}
                />
            );
        default:
            return (
                <p className="answer-note">
                    Учень сфотографує або завантажить розвʼязок, а ви перевірите його вручну. Правильну відповідь
                    вказувати не треба.
                </p>
            );
    }
}
