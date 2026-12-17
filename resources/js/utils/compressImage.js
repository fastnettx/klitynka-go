const MAX_SIDE = 2048;
const MIN_SIZE_TO_COMPRESS = 3 * 1024 * 1024;
const QUALITY = 0.85;

/**
 * Фото з телефона буває 5–12 МБ. Велике зменшуємо до 2048 px по довшій
 * стороні (JPEG): почерк читається так само, а мобільний інтернет учня
 * дякує. Якщо браузер не вміє чи щось пішло не так — шлемо оригінал.
 */
export async function compressImage(file) {
    if (file.size < MIN_SIZE_TO_COMPRESS || typeof createImageBitmap !== 'function') {
        return file;
    }

    try {
        const bitmap = await createImageBitmap(file);
        const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
        const canvas = document.createElement('canvas');
        canvas.width = Math.round(bitmap.width * scale);
        canvas.height = Math.round(bitmap.height * scale);
        canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height);
        bitmap.close?.();

        const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', QUALITY));

        if (!blob || blob.size >= file.size) {
            return file;
        }

        const name = file.name.replace(/\.[^.]+$/, '') || 'photo';

        return new File([blob], `${name}.jpg`, { type: 'image/jpeg' });
    } catch {
        return file;
    }
}
