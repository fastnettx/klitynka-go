import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { visit } from '@/utils/inertiaVisit';

/**
 * Видалення курсу з архіву. Курс в архіві — пауза, за яку встигаєш передумати;
 * видалення забирає теми, завдання, здачі й фото розвʼязків назавжди.
 */
export function DeleteCourseDialog({ course, onClose }) {
    return (
        <ConfirmDialog
            confirmLabel="Видалити"
            onCancel={onClose}
            onConfirm={async () => {
                await visit('delete', `/admin/courses/${course.id}`);
                onClose();
            }}
            title="Видалити курс?"
        >
            Курс «{course.title}» разом із темами, завданнями й здачами буде видалено назавжди. Видалення не скасувати.
        </ConfirmDialog>
    );
}
