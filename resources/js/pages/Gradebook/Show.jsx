import { Link, router } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDayMonth } from '@/utils/formatDate';
import { averageLabel, gradebookCell } from '@/utils/gradebook';
import { formatNumber, gradeLevel } from '@/utils/grading';
import './Gradebook.css';

const MARKS = {
    late: { symbol: '•', label: 'із запізненням' },
    rework: { symbol: '↻', label: 'доопрацювання' },
};

const groupQuery = (group) => (group ? `?${new URLSearchParams({ group })}` : '');

function Cell({ assignment, cell, student }) {
    const view = gradebookCell(cell);
    const label = `${student.name}, «${assignment.title}»: ${view.label}`;
    const content = (
        <>
            <span className="gradebook-value">{view.text}</span>
            {(view.marks ?? []).map((mark) => (
                <span aria-hidden="true" className={`gradebook-mark gradebook-mark--${mark}`} key={mark}>
                    {MARKS[mark].symbol}
                </span>
            ))}
        </>
    );

    return (
        <td className={`gradebook-cell is-${view.tone}`}>
            {cell?.submission_id ? (
                <Link
                    aria-label={label}
                    className="gradebook-cell-inner"
                    href={`/review/${cell.submission_id}`}
                    title={view.label}
                >
                    {content}
                </Link>
            ) : (
                <span aria-label={label} className="gradebook-cell-inner" role="img" title={view.label}>
                    {content}
                </span>
            )}
        </td>
    );
}

function Average({ average }) {
    const level = gradeLevel(average?.grade_12);

    return (
        <td className={`gradebook-average is-${level?.id ?? 'none'}`}>
            <span
                aria-label={averageLabel(average)}
                className="gradebook-cell-inner"
                role="img"
                title={averageLabel(average)}
            >
                {average ? average.grade_12 : '—'}
            </span>
        </td>
    );
}

function Legend() {
    const items = [
        { tone: 'high', text: '10–12', label: 'високий рівень' },
        { tone: 'sufficient', text: '7–9', label: 'достатній' },
        { tone: 'medium', text: '4–6', label: 'середній' },
        { tone: 'initial', text: '1–3', label: 'початковий' },
        { tone: 'submitted', text: 'здано', label: 'чекає перевірки' },
        { tone: 'missing', text: 'пропущено', label: 'дедлайн минув' },
    ];

    return (
        <ul aria-label="Позначки журналу" className="gradebook-legend">
            {items.map((item) => (
                <li key={item.tone}>
                    <span className={`gradebook-legend-swatch is-${item.tone}`}>{item.text}</span>
                    {item.label}
                </li>
            ))}
            <li>
                <span className="gradebook-legend-swatch">↻</span>
                на доопрацюванні — оцінка попередньої спроби
            </li>
            <li>
                <span className="gradebook-legend-swatch">•</span>
                здано із запізненням
            </li>
        </ul>
    );
}

function Table({ book, courseId }) {
    return (
        <div aria-label="Журнал: учні й завдання" className="gradebook-scroll" role="region" tabIndex={0}>
            <table className="gradebook">
                <thead>
                    <tr>
                        <th className="gradebook-corner" scope="col">
                            Учень
                        </th>
                        {book.assignments.map((assignment) => (
                            <th className="gradebook-head" key={assignment.id} scope="col" title={assignment.title}>
                                <span className="gradebook-head-title">{assignment.title}</span>
                                <span className="gradebook-head-meta">
                                    {assignment.due_at ? `до ${formatDayMonth(assignment.due_at)}` : 'без дедлайну'} ·{' '}
                                    {formatNumber(assignment.max_points)} б.
                                </span>
                            </th>
                        ))}
                        <th className="gradebook-head gradebook-average-head" scope="col">
                            Середня
                        </th>
                    </tr>
                </thead>
                <tbody>
                    {book.students.map((student) => (
                        <tr key={student.id}>
                            <th className="gradebook-student" scope="row">
                                <Link href={`/courses/${courseId}/students/${student.id}`}>{student.name}</Link>
                                <GroupBadge group={student.group} />
                            </th>
                            {student.cells.map((cell, index) => (
                                <Cell
                                    assignment={book.assignments[index]}
                                    cell={cell}
                                    key={book.assignments[index].id}
                                    student={student}
                                />
                            ))}
                            <Average average={student.average} />
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

/**
 * Варіанти «Кого показати». `groups` — групи, які людина бачить (архівні теж:
 * їхні підсумкові оцінки потрібні й після кінця року); `{ groups, has_individuals }`
 * теж приймається. «Індивідуальні» — якщо такі учні є й людина їх бачить.
 */
function groupOptions(groups, hasIndividuals) {
    const list = Array.isArray(groups) ? groups : (groups?.groups ?? []);
    const individuals = hasIndividuals ?? (Array.isArray(groups) ? false : Boolean(groups?.has_individuals));

    return [
        { value: '', label: 'Усі учні' },
        ...list.map((item) => ({
            value: String(item.id),
            label: item.is_archived ? `${item.name} (архів)` : item.name,
        })),
        ...(individuals ? [{ value: 'individual', label: 'Індивідуальні' }] : []),
    ];
}

/**
 * Журнал курсу: учні × завдання. Фільтр групи — в адресі (`?group=`), щоб
 * журнал конкретної групи можна було відкрити посиланням і після F5.
 * CSV — звичайне посилання на завантаження з тим самим фільтром.
 */
export default function Show({ can = {}, course, filters = {}, gradebook, groups = [], hasIndividuals }) {
    const group = filters.group ? String(filters.group) : '';
    const book = gradebook ?? { assignments: [], students: [] };
    const hasRows = book.students.length > 0 && book.assignments.length > 0;
    const options = groupOptions(groups, hasIndividuals ?? can.viewIndividuals);

    const changeGroup = (value) => {
        router.get(
            `/courses/${course.id}/gradebook${groupQuery(value)}`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                replace: true,
            },
        );
    };

    return (
        <AppLayout title={`Журнал · ${course.title}`}>
            <div className="gradebook-page">
                <PageHeader
                    actions={
                        <Button
                            disabled={!hasRows}
                            download
                            href={`/courses/${course.id}/gradebook/export${groupQuery(group)}`}
                            icon="download"
                        >
                            Завантажити CSV
                        </Button>
                    }
                    back={{ label: 'До курсу', to: `/courses/${course.id}` }}
                    eyebrow={course.title}
                    title="Журнал"
                />

                <div className="gradebook-toolbar">
                    <Select
                        id="gradebook-group"
                        label="Кого показати"
                        onChange={(event) => changeGroup(event.target.value)}
                        options={options}
                        value={group}
                    />
                </div>

                {book.students.length === 0 && (
                    <EmptyState title={group ? 'У цій групі поки немає учнів' : 'У курсі поки немає учнів'}>
                        Запросіть учнів кодом групи чи індивідуальним запрошенням — і тут зʼявляться їхні оцінки.
                    </EmptyState>
                )}

                {book.students.length > 0 && book.assignments.length === 0 && (
                    <EmptyState
                        action={
                            <Button to={`/courses/${course.id}/assignments/new`} variant="primary">
                                Нове завдання
                            </Button>
                        }
                        title="Завдань ще немає"
                    >
                        Видайте перше завдання — і в журналі зʼявиться колонка з оцінками.
                    </EmptyState>
                )}

                {hasRows && (
                    <>
                        <Table book={book} courseId={course.id} />
                        <Legend />
                    </>
                )}
            </div>
        </AppLayout>
    );
}
