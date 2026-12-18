import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { Input } from '@/components/Input/Input';
import { MathText } from '@/components/MathText/MathText';
import { Modal } from '@/components/Modal/Modal';
import { Skeleton, SkeletonGroup } from '@/components/Skeleton/Skeleton';
import { answerTypeLabel, problemName } from '@/constants/problems';
import { plural } from '@/utils/plural';

const SEARCH_DELAY_MS = 300;

/**
 * Вибір задач із власного банку (лише активних — так вирішує сервер).
 * Уже додані позначені й недоступні; вибране не губиться, коли міняється пошук.
 */
export function ProblemPickerDialog({ addedIds, limit, onAdd, onClose, onLoad }) {
    const [query, setQuery] = useState('');
    const [search, setSearch] = useState('');
    const [result, setResult] = useState({ key: null, status: 'loading', items: [], page: 0, lastPage: 1, error: '' });
    const [reloadToken, setReloadToken] = useState(0);
    const [isLoadingMore, setIsLoadingMore] = useState(false);
    const [selected, setSelected] = useState([]);
    const loadRef = useRef(onLoad);

    useEffect(() => {
        loadRef.current = onLoad;
    });

    useEffect(() => {
        const timer = setTimeout(() => setSearch(query.trim()), SEARCH_DELAY_MS);

        return () => clearTimeout(timer);
    }, [query]);

    useEffect(() => {
        let cancelled = false;

        loadRef
            .current({ search, page: 1 })
            .then((response) => {
                if (!cancelled) {
                    setResult({
                        key: search,
                        status: 'ready',
                        items: response.data,
                        page: response.current_page,
                        lastPage: response.last_page,
                        error: '',
                    });
                }
            })
            .catch((error) => {
                if (!cancelled) {
                    setResult({ key: search, status: 'error', items: [], page: 0, lastPage: 1, error: error.message });
                }
            });

        return () => {
            cancelled = true;
        };
    }, [search, reloadToken]);

    const status = result.key === search ? result.status : 'loading';
    const remaining = Math.max(0, limit - addedIds.length);
    const selectedIds = selected.map((problem) => problem.id);

    const toggle = (problem) =>
        setSelected((current) =>
            current.some((item) => item.id === problem.id)
                ? current.filter((item) => item.id !== problem.id)
                : [...current, problem],
        );

    const loadMore = async () => {
        // Поки вантажилась наступна сторінка, вчитель міг почати новий пошук —
        // тоді стара сторінка до нових результатів не дописується.
        const key = search;
        const isCurrent = (current) => current.key === key;

        setIsLoadingMore(true);

        try {
            const response = await onLoad({ search: key, page: result.page + 1 });

            setResult((current) =>
                isCurrent(current)
                    ? {
                          ...current,
                          items: [...current.items, ...response.data],
                          page: response.current_page,
                          lastPage: response.last_page,
                      }
                    : current,
            );
        } catch (error) {
            setResult((current) => (isCurrent(current) ? { ...current, error: error.message } : current));
        } finally {
            setIsLoadingMore(false);
        }
    };

    return (
        <Modal onClose={onClose} size="lg" title="Задачі з банку">
            <div className="problem-picker">
                <Input
                    autoFocus
                    hint="Шукає в назві й умові. Архівні задачі сюди не потрапляють."
                    label="Пошук"
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder="Наприклад: дроби"
                    type="search"
                    value={query}
                />

                {status === 'loading' && (
                    <SkeletonGroup label="Завантажуємо задачі…">
                        <Skeleton lines={3} />
                    </SkeletonGroup>
                )}

                {status === 'error' && (
                    <Alert
                        action={
                            <Button onClick={() => setReloadToken((token) => token + 1)} size="sm">
                                Спробувати ще раз
                            </Button>
                        }
                        tone="error"
                    >
                        Не вдалося завантажити задачі. {result.error}
                    </Alert>
                )}

                {status === 'ready' && result.items.length === 0 && (
                    <p className="field-hint">
                        {search
                            ? 'Нічого не знайшлося. Спробуйте інше слово.'
                            : 'У вашому банку ще немає активних задач. Створіть їх у розділі «Банк задач».'}
                    </p>
                )}

                {status === 'ready' && result.items.length > 0 && (
                    <ul className="problem-picker-list">
                        {result.items.map((problem) => {
                            const isAdded = addedIds.includes(problem.id);
                            const isSelected = selectedIds.includes(problem.id);

                            return (
                                <li className="problem-picker-item" key={problem.id}>
                                    <Checkbox
                                        checked={isAdded || isSelected}
                                        disabled={isAdded || (!isSelected && selected.length >= remaining)}
                                        label={
                                            <span className="problem-picker-label">
                                                <span className="problem-picker-title">{problemName(problem)}</span>
                                                <span className="problem-picker-meta">
                                                    {answerTypeLabel(problem.answer_type)} ·{' '}
                                                    {plural(problem.default_points, 'бал', 'бали', 'балів')}
                                                    {isAdded && ' · уже в завданні'}
                                                </span>
                                            </span>
                                        }
                                        onChange={() => toggle(problem)}
                                    />
                                    <div className="problem-picker-statement">
                                        <MathText inline>{problem.statement}</MathText>
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                )}

                {status === 'ready' && result.page < result.lastPage && (
                    <Button loading={isLoadingMore} loadingText="Завантажуємо…" onClick={loadMore} size="sm">
                        Показати ще
                    </Button>
                )}

                {remaining === 0 && <Alert>У завданні вже максимальна кількість задач.</Alert>}

                <div className="form-actions">
                    <Button onClick={onClose}>Скасувати</Button>
                    <Button disabled={selected.length === 0} onClick={() => onAdd(selected)} variant="primary">
                        {selected.length === 0
                            ? 'Додати'
                            : `Додати ${plural(selected.length, 'задачу', 'задачі', 'задач')}`}
                    </Button>
                </div>
            </div>
        </Modal>
    );
}
