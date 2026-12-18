import { useState } from 'react';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { Input } from '@/components/Input/Input';
import { plural } from '@/utils/plural';

const toggleId = (ids, id) => (ids.includes(id) ? ids.filter((item) => item !== id) : [...ids, id]);

/**
 * «Кому видати»: весь курс, групи, окремі учні — у будь-якому поєднанні,
 * учень отримає завдання один раз. Обмежений асистент бачить лише свої групи.
 *
 * Після видачі отримувачів можна лише додати: ті, хто вже отримав (`issued`),
 * позначені й не знімаються. У закритому завданні список лише для читання.
 */
export function RecipientsField({
    canIssueToAnyone,
    disabled,
    errors,
    groups,
    issued,
    onChange,
    readOnly,
    students,
    targets,
}) {
    const [studentQuery, setStudentQuery] = useState('');

    const set = (patch) => onChange({ ...targets, ...patch });
    const isIssuedGroup = (id) => issued.course || issued.group_ids.includes(id);
    const isIssuedStudent = (id) => issued.course || issued.student_ids.includes(id);
    const error =
        errors.targets ?? errors['targets.group_ids'] ?? errors['targets.student_ids'] ?? errors['targets.course'];

    // Архівна група лишається у списку, лише якщо її вже обрано: інакше її не зняти.
    const groupOptions = groups.filter((group) => !group.is_archived || targets.group_ids.includes(group.id));
    const query = studentQuery.trim().toLocaleLowerCase('uk');
    const studentOptions = (students ?? []).filter(
        (student) => query === '' || student.name.toLocaleLowerCase('uk').includes(query),
    );

    return (
        <div className="recipients">
            {canIssueToAnyone && (
                <Checkbox
                    checked={targets.course}
                    disabled={disabled || readOnly || issued.course}
                    hint="Усі групи й індивідуальні учні, зокрема ті, хто приєднається пізніше."
                    label="Весь курс"
                    onChange={(event) => set({ course: event.target.checked })}
                />
            )}

            {!targets.course && (
                <>
                    <fieldset className="recipients-group">
                        <legend className="field-label">Групи</legend>

                        {groupOptions.length === 0 ? (
                            <p className="field-hint">У курсі ще немає груп.</p>
                        ) : (
                            <ul className="recipients-list">
                                {groupOptions.map((group) => (
                                    <li key={group.id}>
                                        <Checkbox
                                            checked={targets.group_ids.includes(group.id)}
                                            disabled={disabled || readOnly || isIssuedGroup(group.id)}
                                            label={
                                                <span className="recipients-label">
                                                    <GroupBadge group={group} />
                                                    {typeof group.students_count === 'number' && (
                                                        <span className="recipients-meta">
                                                            {plural(group.students_count, 'учень', 'учні', 'учнів')}
                                                        </span>
                                                    )}
                                                    {group.is_archived && (
                                                        <span className="recipients-meta">в архіві</span>
                                                    )}
                                                    {isIssuedGroup(group.id) && (
                                                        <span className="recipients-meta">уже отримала</span>
                                                    )}
                                                </span>
                                            }
                                            onChange={() => set({ group_ids: toggleId(targets.group_ids, group.id) })}
                                        />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </fieldset>

                    {canIssueToAnyone && students && (
                        <fieldset className="recipients-group">
                            <legend className="field-label">Окремі учні</legend>
                            <p className="field-hint">
                                Персональне завдання — наприклад, індивідуальному учню чи тому, хто пропустив урок.
                            </p>

                            {(students ?? []).length === 0 ? (
                                <p className="field-hint">У курсі ще немає учнів.</p>
                            ) : (
                                <>
                                    {students.length > 8 && (
                                        <Input
                                            disabled={disabled || readOnly}
                                            hideLabel
                                            label="Знайти учня"
                                            onChange={(event) => setStudentQuery(event.target.value)}
                                            placeholder="Знайти учня за імʼям"
                                            type="search"
                                            value={studentQuery}
                                        />
                                    )}
                                    <ul className="recipients-list recipients-list--scroll">
                                        {studentOptions.map((student) => (
                                            <li key={student.id}>
                                                <Checkbox
                                                    checked={targets.student_ids.includes(student.id)}
                                                    disabled={disabled || readOnly || isIssuedStudent(student.id)}
                                                    label={
                                                        <span className="recipients-label">
                                                            <span>{student.name}</span>
                                                            <GroupBadge group={student.group} />
                                                            {isIssuedStudent(student.id) && (
                                                                <span className="recipients-meta">уже отримав</span>
                                                            )}
                                                        </span>
                                                    }
                                                    onChange={() =>
                                                        set({ student_ids: toggleId(targets.student_ids, student.id) })
                                                    }
                                                />
                                            </li>
                                        ))}
                                        {studentOptions.length === 0 && (
                                            <li className="field-hint">Нікого не знайдено.</li>
                                        )}
                                    </ul>
                                </>
                            )}
                        </fieldset>
                    )}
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
