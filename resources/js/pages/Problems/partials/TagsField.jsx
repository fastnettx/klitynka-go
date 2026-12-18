import { useId, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Icon } from '@/components/Icon/Icon';
import { Input } from '@/components/Input/Input';
import { PROBLEM_LIMITS } from '@/constants/problems';
import { addTag } from './problemPayload';

/**
 * Теги задачі: ввести й натиснути Enter або «Додати». Підказки — теги, які
 * викладач уже має в банку, щоб «рівняння» не перетворилось на «Рівняння» й «рівн.».
 */
export function TagsField({ disabled, error, onChange, suggestions = [], tags }) {
    const [input, setInput] = useState('');
    const listId = useId();
    const isFull = tags.length >= PROBLEM_LIMITS.tags;

    const handleAdd = () => {
        onChange(addTag(tags, input));
        setInput('');
    };

    const handleKeyDown = (event) => {
        if (event.key === 'Enter' || event.key === ',') {
            event.preventDefault();
            handleAdd();
        }
    };

    return (
        <div className="tags-field">
            <div className="tags-field-input">
                <Input
                    autoComplete="off"
                    disabled={disabled || isFull}
                    error={error}
                    hint={
                        isFull ? 'Це максимум — 10 тегів.' : 'Наприклад: рівняння, 8 клас, контрольна. Enter — додати.'
                    }
                    label="Теги"
                    list={listId}
                    maxLength={PROBLEM_LIMITS.tagLength}
                    onChange={(event) => setInput(event.target.value)}
                    onKeyDown={handleKeyDown}
                    value={input}
                />
                <Button disabled={disabled || isFull || input.trim() === ''} onClick={handleAdd}>
                    Додати
                </Button>
                <datalist id={listId}>
                    {suggestions
                        .filter((suggestion) => !tags.includes(suggestion))
                        .map((suggestion) => (
                            <option key={suggestion} value={suggestion} />
                        ))}
                </datalist>
            </div>

            {tags.length > 0 && (
                <ul className="tags-field-list" aria-label="Теги задачі">
                    {tags.map((tag) => (
                        <li key={tag}>
                            <button
                                aria-label={`Прибрати тег «${tag}»`}
                                className="tag-chip"
                                disabled={disabled}
                                onClick={() => onChange(tags.filter((item) => item !== tag))}
                                type="button"
                            >
                                {tag}
                                <Icon name="close" size={14} />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
