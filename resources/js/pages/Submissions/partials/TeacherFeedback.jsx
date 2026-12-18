import { formatNumber } from '@/constants/problems';

/**
 * Що викладач сказав про задачу — «червоною ручкою»: бал і нотатка. Колір не
 * єдиний знак — поруч підпис «Викладач».
 */
export function TeacherFeedback({ label = 'Викладач', maxPoints, note, points }) {
    if ((note === null || note === undefined || note === '') && (points === null || points === undefined)) {
        return null;
    }

    return (
        <div className="teacher-feedback">
            <p className="teacher-feedback-label">
                {label}
                {points !== null && points !== undefined && (
                    <span className="teacher-feedback-points">
                        {' '}
                        · {formatNumber(points)} з {maxPoints}
                    </span>
                )}
            </p>
            {note && <p className="teacher-feedback-note">{note}</p>}
        </div>
    );
}
