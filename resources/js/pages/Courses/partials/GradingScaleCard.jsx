import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { gradeLevel } from '@/utils/grading';
import { scaleError } from '@/utils/gradingScale';
import { visit } from './helpers';

function rangeText(rows, index) {
    const upper = index === 0 ? 100 : Number(rows[index - 1].min) - 1;

    return `${rows[index].min}–${upper}%`;
}

const toRows = (thresholds) => thresholds.map((row) => ({ grade: row.grade, min: String(row.min) }));

function ScaleForm({ courseId, isArchived, scale }) {
    const [rows, setRows] = useState(() => toRows(scale.thresholds));
    const [isConfirming, setIsConfirming] = useState(false);
    const error = scaleError(rows);
    const changed = rows.some((row, index) => Number(row.min) !== scale.thresholds[index].min);
    const isDefault = rows.every((row, index) => Number(row.min) === scale.default_thresholds[index].min);

    const change = (grade, value) => {
        setRows((current) => current.map((row) => (row.grade === grade ? { ...row, min: value } : row)));
    };

    // Помилку сервера показує сам діалог і лишається відкритим. Успіх приносить
    // нову шкалу в props — форма монтується заново (key) уже з нею.
    const save = async () => {
        await visit('put', `/courses/${courseId}/grading-scale`, {
            thresholds: rows.map((row) => ({ grade: row.grade, min: Number(row.min) })),
        });
        setIsConfirming(false);
    };

    return (
        <>
            <p className="course-text">
                Відсоток від балів перетворюється на оцінку 1–12 за цими порогами: оцінка — найвища, поріг якої учень
                досяг.
                {scale.is_custom
                    ? ' Пороги курсу відрізняються від стандартної шкали.'
                    : ' Зараз діє стандартна шкала.'}
            </p>

            <div className="scale-grid">
                {rows.map((row, index) => (
                    <div className={`scale-row is-${gradeLevel(row.grade)?.id ?? 'none'}`} key={row.grade}>
                        <span className="scale-grade">{row.grade}</span>
                        <Input
                            disabled={isArchived || row.grade === 1}
                            hideLabel
                            id={`scale-min-${row.grade}`}
                            inputMode="numeric"
                            label={`Оцінка ${row.grade}: від скількох відсотків`}
                            onChange={(event) => change(row.grade, event.target.value)}
                            value={row.min}
                        />
                        <span className="scale-range">{error ? '' : rangeText(rows, index)}</span>
                    </div>
                ))}
            </div>

            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}
            {isArchived && <Alert>Курс в архіві — шкалу змінити не можна.</Alert>}

            <div className="form-actions">
                <Button disabled={isArchived || isDefault} onClick={() => setRows(toRows(scale.default_thresholds))}>
                    Стандартна шкала
                </Button>
                <Button
                    disabled={isArchived || !changed || error !== null}
                    onClick={() => setIsConfirming(true)}
                    variant="primary"
                >
                    Зберегти шкалу
                </Button>
            </div>

            {isConfirming && (
                <ConfirmDialog
                    confirmLabel="Зберегти й перерахувати"
                    onCancel={() => setIsConfirming(false)}
                    onConfirm={save}
                    title="Перерахувати оцінки курсу?"
                    tone="primary"
                >
                    Оцінки всіх уже перевірених робіт курсу буде перераховано за новою шкалою — в журналі, у прогресі й
                    в учнів. Бали та відсотки не зміняться.
                </ConfirmDialog>
            )}
        </>
    );
}

/** Шкала оцінок курсу (prop `gradingScale`): змінює викладач курсу чи адміністратор. */
export function GradingScaleCard({ courseId, isArchived, scale }) {
    return (
        <Card as="section">
            <div className="form-stack">
                <h2 className="course-heading">Шкала оцінок</h2>
                <ScaleForm
                    courseId={courseId}
                    isArchived={isArchived}
                    key={JSON.stringify(scale.thresholds)}
                    scale={scale}
                />
            </div>
        </Card>
    );
}
