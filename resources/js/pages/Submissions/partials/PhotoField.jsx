import { useRef, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { PhotoViewer } from '@/components/PhotoViewer/PhotoViewer';
import { compressImage } from '@/utils/compressImage';

const PHOTO_LIMITS = { count: 5, sizeMb: 10 };
const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

/**
 * Фото розвʼязку до задачі: до 5, JPG / PNG / WebP до 10 МБ. На телефоні
 * кнопка пропонує камеру або галерею (без `capture` — щоб лишався вибір).
 * Мініатюра відкриває фото на весь екран: його можна збільшити й повернути.
 */
export function PhotoField({ disabled, label, number, onDelete, onUpload, photos, required = false }) {
    const inputRef = useRef(null);
    const [isUploading, setIsUploading] = useState(false);
    const [deletingId, setDeletingId] = useState(null);
    const [error, setError] = useState('');
    const left = PHOTO_LIMITS.count - photos.length;

    const handleFiles = async (event) => {
        const files = [...event.target.files].slice(0, Math.max(0, left));
        event.target.value = '';
        setError('');

        if (files.length === 0) {
            return;
        }

        setIsUploading(true);

        try {
            for (const original of files) {
                if (!PHOTO_TYPES.includes(original.type)) {
                    throw new Error('Можна додати фото JPG, PNG або WebP.');
                }

                const file = await compressImage(original);

                if (file.size > PHOTO_LIMITS.sizeMb * 1024 * 1024) {
                    throw new Error(`Фото «${original.name}» більше за ${PHOTO_LIMITS.sizeMb} МБ.`);
                }

                await onUpload(file);
            }
        } catch (uploadError) {
            setError(uploadError.errors?.file?.[0] ?? uploadError.message);
        } finally {
            setIsUploading(false);
        }
    };

    const handleDelete = async (photo) => {
        // Другий клік до відповіді сервера видаляв би вже видалене — і показав би помилку.
        if (deletingId === photo.id) {
            return;
        }

        setError('');
        setDeletingId(photo.id);

        try {
            await onDelete(photo);
        } catch (deleteError) {
            setError(deleteError.message);
        } finally {
            // Поки йшов цей запит, могли почати видаляти інше фото — його не чіпаємо.
            setDeletingId((current) => (current === photo.id ? null : current));
        }
    };

    return (
        <div className="answer-photos">
            <p className="field-label">
                {label}
                {!required && <span className="answer-photos-optional"> — необовʼязково</span>}
            </p>

            <PhotoViewer
                deleteLabel={(index) => `Видалити фото ${index + 1} до задачі ${number}`}
                deletingId={deletingId}
                label={`${label} до задачі ${number}`}
                onDelete={disabled ? undefined : handleDelete}
                photos={photos}
                thumbLabel={(index) => `Фото ${index + 1} до задачі ${number}`}
            />

            {!disabled && (
                <>
                    <input
                        accept={PHOTO_TYPES.join(',')}
                        className="visually-hidden"
                        multiple
                        onChange={handleFiles}
                        ref={inputRef}
                        tabIndex={-1}
                        type="file"
                    />
                    <Button
                        disabled={left <= 0}
                        icon="image"
                        loading={isUploading}
                        loadingText="Завантажуємо…"
                        onClick={() => inputRef.current?.click()}
                        size="sm"
                    >
                        {left <= 0 ? 'Уже 5 фото' : 'Додати фото'}
                    </Button>
                </>
            )}

            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}
