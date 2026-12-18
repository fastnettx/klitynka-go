import { useRef, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { IconButton } from '@/components/IconButton/IconButton';
import { FIGURE_ACCEPT, PROBLEM_LIMITS } from '@/constants/problems';

const ALLOWED_TYPES = FIGURE_ACCEPT.split(',');

/** Те саме, що перевірить сервер, — щоб не чекати відповіді на очевидне. */
function figureProblem(file) {
    if (!ALLOWED_TYPES.includes(file.type)) {
        return 'Підходять лише малюнки PNG, JPG або WebP.';
    }

    if (file.size > PROBLEM_LIMITS.figureBytes) {
        return 'Малюнок завеликий: не більше 5 МБ.';
    }

    return '';
}

/**
 * Малюнки до умови. Завантажуються одразу на сервер, тому в новій задачі
 * зʼявляються після першого збереження.
 */
export function FiguresField({ disabled, figures, onDelete, onUpload, problemId }) {
    const inputRef = useRef(null);
    const [error, setError] = useState('');
    const [isUploading, setIsUploading] = useState(false);
    const [figureToDelete, setFigureToDelete] = useState(null);

    if (!problemId) {
        return (
            <p className="field-hint">Малюнки (до 3, PNG, JPG або WebP) можна додати одразу після збереження задачі.</p>
        );
    }

    const isFull = figures.length >= PROBLEM_LIMITS.figures;

    const handleFile = async (event) => {
        const file = event.target.files?.[0];

        event.target.value = '';

        if (!file) {
            return;
        }

        const problem = figureProblem(file);

        if (problem) {
            setError(problem);

            return;
        }

        setError('');
        setIsUploading(true);

        try {
            await onUpload(file);
        } catch (uploadError) {
            setError(uploadError.message);
        } finally {
            setIsUploading(false);
        }
    };

    return (
        <div className="figures-field">
            {figures.length > 0 && (
                <ul className="figures-field-list">
                    {figures.map((figure, index) => (
                        <li key={figure.id}>
                            {figure.url ? (
                                <img alt={`Малюнок ${index + 1}`} src={figure.url} />
                            ) : (
                                <span>Малюнок {index + 1}</span>
                            )}
                            <IconButton
                                disabled={disabled}
                                icon="trash"
                                label={`Видалити малюнок ${index + 1}`}
                                onClick={() => setFigureToDelete({ figure, number: index + 1 })}
                                variant="secondary"
                            />
                        </li>
                    ))}
                </ul>
            )}

            <input
                accept={FIGURE_ACCEPT}
                aria-hidden="true"
                className="visually-hidden"
                onChange={handleFile}
                ref={inputRef}
                tabIndex={-1}
                type="file"
            />

            <div className="figures-field-actions">
                <Button
                    disabled={disabled || isFull}
                    icon="image"
                    loading={isUploading}
                    loadingText="Завантажуємо…"
                    onClick={() => inputRef.current?.click()}
                >
                    Додати малюнок
                </Button>
                <span className="field-hint">
                    {isFull
                        ? 'Це максимум — 3 малюнки.'
                        : `PNG, JPG або WebP до 5 МБ, не більше ${PROBLEM_LIMITS.figures}.`}
                </span>
            </div>

            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}

            {figureToDelete && (
                <ConfirmDialog
                    confirmLabel="Видалити малюнок"
                    onCancel={() => setFigureToDelete(null)}
                    onConfirm={async () => {
                        await onDelete(figureToDelete.figure);
                        setFigureToDelete(null);
                    }}
                    title={`Видалити малюнок ${figureToDelete.number}?`}
                >
                    Малюнок зникне з умови задачі.
                </ConfirmDialog>
            )}
        </div>
    );
}
