import { closestCenter, DndContext, KeyboardSensor, PointerSensor, useSensor, useSensors } from '@dnd-kit/core';
import {
    SortableContext,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Link } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { Icon } from '@/components/Icon/Icon';
import { Select } from '@/components/Select/Select';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { Tabs } from '@/components/Tabs/Tabs';
import { SUBMISSION_STATUSES } from '@/constants/submissionStatuses';
import { REVIEW_COLUMNS } from '@/utils/boardOrdering';
import { formatDeadline } from '@/utils/formatDate';
import { plural } from '@/utils/plural';

const VIEWS = [
    { id: 'board', label: 'Дошка' },
    { id: 'list', label: 'Список' },
];

const COLUMN_HINTS = {
    submitted: 'Нових здач немає.',
    returned: 'Повернутих на доопрацювання немає.',
    graded: 'Оцінених ще немає.',
};

const SCREEN_READER_INSTRUCTIONS = {
    draggable:
        'Щоб змінити порядок у колонці, натисніть пробіл, стрілками вгору й униз оберіть місце й натисніть пробіл ще раз. Esc — скасувати.',
};

function announcements(cards) {
    const position = (id) => cards.findIndex((card) => card.id === id) + 1;

    return {
        onDragStart: ({ active }) => `Здачу ${position(active.id)} взято.`,
        onDragOver: ({ over }) => (over ? `Місце ${position(over.id)}.` : 'Поза колонкою.'),
        onDragEnd: ({ over }) =>
            over ? `Здачу поставлено на місце ${position(over.id)}.` : 'Здачу повернуто на місце.',
        onDragCancel: () => 'Переміщення скасовано.',
    };
}

function CardBody({ card }) {
    return (
        <>
            <span className="queue-card-meta">
                <GroupBadge group={card.student.group} />
                {card.attempt > 1 && <Badge tone="warning">спроба {card.attempt}</Badge>}
                {card.is_late && <Badge tone="danger">із запізненням</Badge>}
            </span>
            <span className="queue-card-assignment">{card.assignment.title}</span>
            <span className="queue-card-footer">
                {card.status === 'submitted' ? (
                    <>
                        <span>здано {formatDeadline(card.submitted_at)}</span>
                        {card.unchecked_count > 0 && <Badge tone="pen">чекає балів: {card.unchecked_count}</Badge>}
                    </>
                ) : (
                    <GradeBadge
                        grade={card.status === 'graded' ? card.grade_12 : null}
                        maxScore={card.max_score}
                        percent={card.percent}
                        score={card.score}
                    />
                )}
            </span>
        </>
    );
}

function SortableCard({ card, index, linkTo }) {
    const { attributes, listeners, setActivatorNodeRef, setNodeRef, transform, transition, isDragging } = useSortable({
        id: card.id,
    });

    return (
        <li
            className={`queue-card${isDragging ? ' is-dragging' : ''}`}
            ref={setNodeRef}
            style={{ transform: CSS.Transform.toString(transform), transition }}
        >
            <button
                aria-label={`Перемістити здачу ${index + 1}: ${card.student.name}`}
                className="queue-card-handle"
                ref={setActivatorNodeRef}
                type="button"
                {...attributes}
                {...listeners}
            >
                <Icon name="drag" size={18} />
            </button>
            <div className="queue-card-main">
                <Link className="queue-card-link" href={linkTo(card)}>
                    {card.student.name}
                </Link>
                <CardBody card={card} />
            </div>
        </li>
    );
}

/**
 * Колонка дошки — окремий DndContext: картку можна перетягнути лише в межах
 * своєї колонки (рішення замовника, розділ 8). Оцінити чи повернути — лише
 * з екрана перевірки.
 */
function BoardColumn({ cards, column, linkTo, onReorder }) {
    const sensors = useSensors(
        useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );
    const status = SUBMISSION_STATUSES[column];
    const headingId = `queue-column-${column}`;

    return (
        <section aria-labelledby={headingId} className="queue-column" style={{ '--column-color': status.color }}>
            <h2 className="queue-column-title" id={headingId}>
                {status.label} <span className="queue-column-count">{cards.length}</span>
            </h2>
            {cards.length === 0 ? (
                <p className="field-hint">{COLUMN_HINTS[column]}</p>
            ) : (
                <DndContext
                    accessibility={{
                        announcements: announcements(cards),
                        screenReaderInstructions: SCREEN_READER_INSTRUCTIONS,
                    }}
                    collisionDetection={closestCenter}
                    onDragEnd={({ active, over }) => over && onReorder(active.id, over.id)}
                    sensors={sensors}
                >
                    <SortableContext items={cards.map((card) => card.id)} strategy={verticalListSortingStrategy}>
                        <ol className="queue-cards">
                            {cards.map((card, index) => (
                                <SortableCard card={card} index={index} key={card.id} linkTo={linkTo} />
                            ))}
                        </ol>
                    </SortableContext>
                </DndContext>
            )}
        </section>
    );
}

function QueueList({ columns, linkTo }) {
    const cards = REVIEW_COLUMNS.flatMap((column) => columns[column]);

    return (
        <ul className="queue-list">
            {cards.map((card) => (
                <li className="queue-list-item" key={card.id}>
                    <Link className="queue-card-link" href={linkTo(card)}>
                        {card.student.name}
                    </Link>
                    <StatusPill late={card.is_late} status={card.status} />
                    <CardBody card={card} />
                </li>
            ))}
        </ul>
    );
}

function Filters({ filters, onChange, options }) {
    return (
        <div className="queue-filters">
            <Select label="Група" onChange={(event) => onChange('group', event.target.value)} value={filters.group}>
                <option value="">Усі групи</option>
                {options.groups.map((group) => (
                    <option key={group.id} value={group.id}>
                        {group.name}
                    </option>
                ))}
                {options.hasIndividuals && <option value="individual">Індивідуальні учні</option>}
            </Select>
            <Select label="Учень" onChange={(event) => onChange('student', event.target.value)} value={filters.student}>
                <option value="">Усі учні</option>
                {options.students.map((student) => (
                    <option key={student.id} value={student.id}>
                        {student.name}
                    </option>
                ))}
            </Select>
            <Select
                label="Завдання"
                onChange={(event) => onChange('assignment', event.target.value)}
                value={filters.assignment}
            >
                <option value="">Усі завдання</option>
                {options.assignments.map((assignment) => (
                    <option key={assignment.id} value={assignment.id}>
                        {assignment.title}
                    </option>
                ))}
            </Select>
        </div>
    );
}

/**
 * Черга перевірки: дошка «Здано · Повернуто · Оцінено» або список, фільтри
 * за групою, учнем і завданням. `filters` — значення полів (рядки, порожньо — усі).
 */
export function QueueView({
    columns,
    filters,
    hasFilters,
    linkTo,
    onChangeFilter,
    onChangeView,
    onClearFilters,
    onReorder,
    options,
    view,
}) {
    const total = REVIEW_COLUMNS.reduce((sum, column) => sum + columns[column].length, 0);

    return (
        <>
            <Filters filters={filters} onChange={onChangeFilter} options={options} />

            <Tabs label="Вигляд черги" onChange={onChangeView} tabs={VIEWS} value={view}>
                {total === 0 ? (
                    <EmptyState
                        action={
                            hasFilters && (
                                <Button onClick={onClearFilters} variant="ghost">
                                    Скинути фільтри
                                </Button>
                            )
                        }
                        title={hasFilters ? 'За цими фільтрами нічого немає' : 'Поки нічого перевіряти'}
                    >
                        {hasFilters ? 'Спробуйте інші фільтри.' : 'Коли учні здадуть роботи, вони зʼявляться тут.'}
                    </EmptyState>
                ) : (
                    <div className="queue-content">
                        <p className="field-hint">
                            {plural(columns.submitted.length, 'робота чекає', 'роботи чекають', 'робіт чекають')}{' '}
                            перевірки.
                            {view === 'board' &&
                                ' Порядок у колонці можна змінити перетягуванням — він запамʼятається в цьому браузері.'}
                        </p>
                        {view === 'board' ? (
                            <div className="queue-board">
                                {REVIEW_COLUMNS.map((column) => (
                                    <BoardColumn
                                        cards={columns[column]}
                                        column={column}
                                        key={column}
                                        linkTo={linkTo}
                                        onReorder={onReorder}
                                    />
                                ))}
                            </div>
                        ) : (
                            <QueueList columns={columns} linkTo={linkTo} />
                        )}
                    </div>
                )}
            </Tabs>
        </>
    );
}
