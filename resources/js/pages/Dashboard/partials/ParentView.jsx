import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { Input } from '@/components/Input/Input';
import { Select } from '@/components/Select/Select';
import { NmtHistoryCard } from '@/components/NmtHistory/NmtHistory';
import { PuzzleSummary } from '@/components/PuzzleSummary/PuzzleSummary';
import { StudentProgress } from '@/components/StudentProgress/StudentProgress';
import { Tabs } from '@/components/Tabs/Tabs';
import { translateFormErrors } from '@/i18n/errors.uk';
import { visit } from '@/utils/inertiaVisit';

/** Батькам — остання спроба дитини: і пропущене відкривається, щоб побачити завдання. */
const linkFor = (cell) => (cell.latest_submission_id ? `/submissions/${cell.latest_submission_id}` : null);

/** Обрані дитина й курс — в адресі, щоб після F5 лишалися ті самі. */
function select(params) {
    router.get('/dashboard', params, { preserveScroll: true, preserveState: true, replace: true });
}

/** Код дитини з її профілю. Відмову сервера показуємо біля поля. */
function LinkChildForm({ onCancel }) {
    const form = useForm({ code: '' });
    // Пусте поле ловимо тут, без запиту; відмову сервера (англійською) — перекладаємо.
    const [emptyError, setEmptyError] = useState('');
    const error = emptyError || translateFormErrors(form.errors).code;

    const submit = (event) => {
        event.preventDefault();

        if (!form.data.code.trim()) {
            setEmptyError('Введіть код із профілю дитини.');

            return;
        }

        form.transform((data) => ({ code: data.code.trim() }));
        form.post('/children', {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onCancel?.();
            },
        });
    };

    return (
        <form className="form-stack parent-link-form" noValidate onSubmit={submit}>
            <Input
                autoCapitalize="characters"
                autoComplete="off"
                disabled={form.processing}
                error={error}
                hint="Дитина знайде його в «Профілі», у розділі «Батьки». Код одноразовий і діє 7 днів."
                label="Код дитини"
                maxLength={32}
                name="child-code"
                onChange={(event) => {
                    form.setData('code', event.target.value.toUpperCase());
                    form.clearErrors('code');
                    setEmptyError('');
                }}
                placeholder="Наприклад, K7M2 QXPA"
                spellCheck={false}
                value={form.data.code}
            />
            <div className="form-actions">
                <Button loading={form.processing} loadingText="Перевіряємо…" type="submit" variant="primary">
                    Привʼязати
                </Button>
                {onCancel && (
                    <Button onClick={onCancel} variant="ghost">
                        Скасувати
                    </Button>
                )}
            </div>
        </form>
    );
}

function ChildPanel({ child, course, nmt, progress, puzzles }) {
    const [isConfirming, setIsConfirming] = useState(false);

    return (
        <div className="parent-child">
            <div className="parent-child-head">
                {child.courses.length > 1 ? (
                    <Select
                        id={`parent-course-${child.id}`}
                        label="Курс"
                        onChange={(event) => select({ child: child.id, course: event.target.value })}
                        options={child.courses.map((item) => ({ value: String(item.id), label: item.title }))}
                        value={String(course.id)}
                    />
                ) : (
                    course && (
                        <p className="parent-child-course">
                            {course.title}
                            {course.teacher && <span> · {course.teacher.name}</span>}
                        </p>
                    )
                )}
                <Button onClick={() => setIsConfirming(true)} size="sm" variant="ghost">
                    Прибрати з кабінету
                </Button>
            </div>

            {!course && (
                <EmptyState title="Дитина ще не в жодному курсі">
                    Щойно вона приєднається до курсу за кодом викладача, тут зʼявляться її оцінки й роботи.
                </EmptyState>
            )}

            {course && progress && <StudentProgress linkFor={linkFor} progress={progress} />}

            <NmtHistoryCard attempts={nmt} />

            {puzzles && (puzzles.solved > 0 || puzzles.stars > 0) && (
                <Card aria-label="Цікаві задачі" as="section">
                    <h3 className="parent-puzzles-title">Цікаві задачі</h3>
                    <PuzzleSummary summary={puzzles} />
                </Card>
            )}

            {isConfirming && (
                <ConfirmDialog
                    confirmLabel="Прибрати"
                    onCancel={() => setIsConfirming(false)}
                    onConfirm={async () => {
                        await visit('delete', `/children/${child.id}`);
                        setIsConfirming(false);
                    }}
                    title="Прибрати дитину з кабінету?"
                >
                    {child.name} зникне з вашого кабінету, і ви більше не бачитимете оцінок і робіт дитини. Повернути
                    можна новим кодом із профілю дитини.
                </ConfirmDialog>
            )}
        </div>
    );
}

/**
 * Кабінет батьків: діти → курси → оцінки, пропущені роботи й графік. Лише
 * перегляд. `linked` — діти з курсами (prop `children`); `selection` — `{ child, course,
 * progress }` від сервера (обране з `?child=&course=`, за замовчуванням перші).
 */
export function ParentView({ linked: list = [], nmt = null, puzzles = null, selection }) {
    const [isAdding, setIsAdding] = useState(false);

    if (list.length === 0) {
        return (
            <div className="parent-home">
                <EmptyState title="Привʼяжіть акаунт дитини">
                    Попросіть дитину відкрити «Профіль» → «Батьки» й натиснути «Отримати код». Ви бачитимете її оцінки,
                    роботи й пропущені завдання, але нічого не зможете змінити.
                </EmptyState>
                <Card aria-label="Привʼязати дитину" as="section" className="parent-link-card">
                    <LinkChildForm />
                </Card>
            </div>
        );
    }

    const child = list.find((item) => String(item.id) === String(selection?.child)) ?? list[0];
    const course =
        child.courses.find((item) => String(item.id) === String(selection?.course)) ?? child.courses[0] ?? null;
    const panel = (
        <ChildPanel
            child={child}
            course={course}
            key={child.id}
            nmt={nmt}
            progress={selection?.progress ?? null}
            puzzles={puzzles}
        />
    );

    return (
        <div className="parent-home">
            {list.length > 1 ? (
                <Tabs
                    label="Діти"
                    onChange={(id) => select({ child: id })}
                    tabs={list.map((item) => ({ id: item.id, label: item.name }))}
                    value={child.id}
                >
                    {panel}
                </Tabs>
            ) : (
                <>
                    <h2 className="parent-child-name">{child.name}</h2>
                    {panel}
                </>
            )}

            {isAdding ? (
                <Card aria-label="Привʼязати ще одну дитину" as="section" className="parent-link-card">
                    <LinkChildForm onCancel={() => setIsAdding(false)} />
                </Card>
            ) : (
                <div className="form-actions">
                    <Button icon="plus" onClick={() => setIsAdding(true)}>
                        Додати дитину
                    </Button>
                </div>
            )}
        </div>
    );
}
