import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { MathText } from '@/components/MathText/MathText';
import { Select } from '@/components/Select/Select';
import { NMT_LIMITS, NMT_SECTIONS } from '@/constants/nmt';
import { answerTypeLabel } from '@/constants/problems';
import { plural } from '@/utils/plural';
import { moveItem, toItem, totalPoints } from './composition';

const SEARCH_DELAY_MS = 300;

/** Назва й умова: за самою назвою задачу не завжди впізнати. */
function ProblemText({ problem }) {
    return (
        <div className="nmt-problem-text">
            {problem.title && <strong>{problem.title}</strong>}
            <MathText>{problem.statement}</MathText>
            <span className="field-hint">{answerTypeLabel(problem.answer_type)}</span>
        </div>
    );
}

/** Пошук у банку: міняє лише `bank` сторінки, набраний склад тесту не губиться. */
function Bank({ addedIds, bank, onAdd, search }) {
    const [query, setQuery] = useState(search);
    const sent = useRef(search);

    useEffect(() => {
        const value = query.trim();

        if (value === sent.current) {
            return undefined;
        }

        const timer = setTimeout(() => {
            sent.current = value;
            router.reload({ data: { search: value }, only: ['bank', 'search'], replace: true });
        }, SEARCH_DELAY_MS);

        return () => clearTimeout(timer);
    }, [query]);

    const available = bank.filter((problem) => !addedIds.includes(problem.id));

    return (
        <Card as="section" aria-labelledby="nmt-bank">
            <h2 id="nmt-bank">Додати з банку</h2>
            <Input
                hint="Назва, умова або тег. Показуємо до 30 останніх активних задач вашого банку з автоперевіркою."
                label="Пошук задач"
                onChange={(event) => setQuery(event.target.value)}
                type="search"
                value={query}
            />
            {available.length === 0 ? (
                <p className="field-hint">
                    {bank.length > 0
                        ? 'Усі знайдені задачі вже в тесті.'
                        : 'Нічого не знайшлося. Задачі створюють у розділі «Банк задач».'}
                </p>
            ) : (
                <ul className="nmt-problems">
                    {available.map((problem) => (
                        <li key={problem.id}>
                            <ProblemText problem={problem} />
                            <Button
                                aria-label={`Додати задачу «${problem.title ?? problem.id}»`}
                                icon="plus"
                                onClick={() => onAdd(problem)}
                                size="sm"
                            >
                                Додати
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

/** Складач тесту: порядок, бали й тема кожної задачі. Зберігається все одразу. */
export function Composer({ bank, error, isDirty, isSaving, items, onChange, onSave, readOnly, search, test, topics }) {
    const total = totalPoints(items);
    const isFull = test.kind === 'full';
    const change = (index, changes) =>
        onChange(items.map((item, current) => (current === index ? { ...item, ...changes } : item)));
    const withoutTopic = items.filter((item) => !item.nmt_topic_id).length;

    return (
        <>
            <Card as="section" aria-labelledby="nmt-composition">
                <h2 id="nmt-composition">Задачі тесту</h2>
                <p>
                    {plural(items.length, 'задача', 'задачі', 'задач')}, {plural(total, 'бал', 'бали', 'балів')}
                    {isFull && test.scale_max !== null && ` із ${test.scale_max} за шкалою ${test.year} року`}
                </p>
                {withoutTopic > 0 && (
                    <p className="field-hint">
                        Без теми: {plural(withoutTopic, 'задача', 'задачі', 'задач')}. У розборі за темами їх не буде.
                    </p>
                )}

                {items.length > 0 && (
                    <ol className="nmt-problems">
                        {items.map((item, index) => (
                            <li key={item.id}>
                                <span className="nmt-problem-number">{index + 1}</span>
                                <ProblemText problem={item} />
                                <div className="nmt-problem-fields">
                                    <Input
                                        aria-label={`Бали, задача ${index + 1}`}
                                        disabled={readOnly}
                                        label="Бали"
                                        max={NMT_LIMITS.points}
                                        min={1}
                                        onChange={(event) => change(index, { points: event.target.value })}
                                        type="number"
                                        value={item.points}
                                    />
                                    <Select
                                        aria-label={`Тема, задача ${index + 1}`}
                                        disabled={readOnly}
                                        label="Тема"
                                        onChange={(event) =>
                                            change(index, { nmt_topic_id: Number(event.target.value) || null })
                                        }
                                        value={item.nmt_topic_id ?? ''}
                                    >
                                        <option value="">Без теми</option>
                                        {Object.entries(NMT_SECTIONS).map(([section, label]) => (
                                            <optgroup key={section} label={label}>
                                                {topics
                                                    .filter((topic) => topic.section === section)
                                                    .map((topic) => (
                                                        <option key={topic.id} value={topic.id}>
                                                            {topic.name}
                                                        </option>
                                                    ))}
                                            </optgroup>
                                        ))}
                                    </Select>
                                </div>
                                {!readOnly && (
                                    <div className="nmt-topic-actions">
                                        <IconButton
                                            disabled={index === 0}
                                            icon="arrowUp"
                                            label={`Задачу ${index + 1} вище`}
                                            onClick={() => onChange(moveItem(items, index, -1))}
                                        />
                                        <IconButton
                                            disabled={index === items.length - 1}
                                            icon="arrowDown"
                                            label={`Задачу ${index + 1} нижче`}
                                            onClick={() => onChange(moveItem(items, index, 1))}
                                        />
                                        <IconButton
                                            icon="close"
                                            label={`Прибрати задачу ${index + 1} з тесту`}
                                            onClick={() => onChange(items.filter((_, current) => current !== index))}
                                        />
                                    </div>
                                )}
                            </li>
                        ))}
                    </ol>
                )}

                {error && <Alert tone="error">{error}</Alert>}
                {!readOnly && (
                    <div className="form-actions">
                        <Button disabled={!isDirty} loading={isSaving} onClick={onSave} variant="primary">
                            Зберегти склад
                        </Button>
                    </div>
                )}
            </Card>

            {!readOnly && items.length < NMT_LIMITS.problems && (
                <Bank
                    addedIds={items.map((item) => item.id)}
                    bank={bank}
                    onAdd={(problem) => onChange([...items, toItem(problem, test, NMT_LIMITS.points)])}
                    search={search}
                />
            )}
        </>
    );
}
