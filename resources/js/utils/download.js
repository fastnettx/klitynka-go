/** Зберегти файл, отриманий запитом, так, ніби людина клацнула посилання. */
export function saveBlob(blob, filename) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');

    link.href = url;
    link.download = filename;
    document.body.append(link);
    link.click();
    link.remove();
    // Даємо браузеру почати завантаження, перш ніж звільнити посилання.
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}
