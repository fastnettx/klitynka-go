import { plural } from '@/utils/plural';

/**
 * Форма завдання ↔ тіло запиту. Задачі у формі тримають і саму задачу —
 * щоб показати назву й тип без повторного запиту.
 */
export const EMPTY_TARGETS = { course: false, group_ids: [], student_ids: [] };

export function emptyAssignmentForm({ topicId = '', groupId = null } = {}) {
    return {
        title: '',
        instructions: '',
        topic_id: topicId ? String(topicId) : '',
        kind: 'homework',
        due_at: '',
        allow_late: false,
        attempts_limit: '1',
        show_answers_after: 'after_grade',
        items: [],
        targets: { ...EMPTY_TARGETS, group_ids: groupId ? [Number(groupId)] : [] },
    };
}

export const ASSIGNMENT_FIELDS = [
    'title',
    'instructions',
    'topic_id',
    'kind',
    'due_at',
    'allow_late',
    'attempts_limit',
    'show_answers_after',
    'problems',
    'targets',
    'targets.group_ids',
    'targets.student_ids',
];

const pad = (value) => String(value).padStart(2, '0');

/** ISO з сервера → значення для `<input type="datetime-local">` у часовому поясі людини. */
export function toLocalInput(iso) {
    if (!iso) {
        return '';
    }

    const date = new Date(iso);

    if (Number.isNaN(date.getTime())) {
        return '';
    }

    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Місцевий час із поля → ISO в UTC, щоб сервер не гадав про пояс. */
export function fromLocalInput(value) {
    if (!value) {
        return null;
    }

    const date = new Date(value);

    return Number.isNaN(date.getTime()) ? value : date.toISOString();
}

export function assignmentToForm(assignment) {
    return {
        title: assignment.title ?? '',
        instructions: assignment.instructions ?? '',
        topic_id: assignment.topic_id ? String(assignment.topic_id) : '',
        kind: assignment.kind,
        due_at: toLocalInput(assignment.due_at),
        allow_late: Boolean(assignment.allow_late),
        attempts_limit: String(assignment.attempts_limit ?? 1),
        show_answers_after: assignment.show_answers_after,
        items: (assignment.problems ?? []).map((item) => ({
            problem_id: item.problem_id,
            points: String(item.points),
            problem: item.problem,
        })),
        targets: {
            course: Boolean(assignment.targets?.course),
            group_ids: [...(assignment.targets?.group_ids ?? [])],
            student_ids: [...(assignment.targets?.student_ids ?? [])],
        },
    };
}

// Порожнє чи нечислове значення йде на сервер як є: валідація скаже, що не так,
// і помилка стане під полем, а не зникне через тихе перетворення на 0.
const toInteger = (value) => (/^\d+$/.test(String(value).trim()) ? Number(value) : value);

export function formToPayload(form) {
    return {
        title: form.title.trim(),
        instructions: form.instructions.trim() === '' ? null : form.instructions,
        topic_id: form.topic_id === '' ? null : Number(form.topic_id),
        kind: form.kind,
        due_at: fromLocalInput(form.due_at),
        allow_late: form.allow_late,
        attempts_limit: toInteger(form.attempts_limit),
        show_answers_after: form.show_answers_after,
        problems: form.items.map((item) => ({ problem_id: item.problem_id, points: toInteger(item.points) })),
        targets: normalizeTargets(form.targets),
    };
}

// Якщо видано всьому курсу, групи й учні нічого не додають — не надсилаємо їх.
function normalizeTargets(targets) {
    return targets.course
        ? { course: true, group_ids: [], student_ids: [] }
        : { course: false, group_ids: [...targets.group_ids], student_ids: [...targets.student_ids] };
}

/** Сума балів; поле з помилкою (порожнє, дробове) не рахується. */
export function totalPoints(items) {
    return items.reduce((sum, item) => sum + (/^\d+$/.test(String(item.points).trim()) ? Number(item.points) : 0), 0);
}

/**
 * «Отримають 12 учнів у 2 групах і 3 індивідуальних». Числа — з сервера:
 * той самий розрахунок, що й при видачі. `issued` — уже видане завдання:
 * числа рахуються з поточних груп, тож це «отримувачі зараз», а скільки
 * здач видано — показує лічильник «здали X/N».
 */
export function recipientsText({ groups = 0, individuals = 0, students = 0 } = {}, { issued = false } = {}) {
    if (students === 0) {
        return 'Зараз серед отримувачів немає жодного учня. Учні груп отримають завдання, коли приєднаються.';
    }

    const total = plural(students, 'учень', 'учні', 'учнів');
    const inGroups = `у ${plural(groups, 'групі', 'групах', 'групах')}`;
    // `students` — усі отримувачі, тож частина з груп — це решта після індивідуальних.
    const phrase =
        groups === 0
            ? plural(students, 'індивідуальний учень', 'індивідуальні учні', 'індивідуальних учнів')
            : individuals === 0
              ? `${total} ${inGroups}`
              : `${total}: ${students - individuals} ${inGroups} і ${plural(individuals, 'індивідуальний', 'індивідуальних', 'індивідуальних')}`;

    if (issued) {
        return `Отримувачі зараз — ${phrase}`;
    }

    return `${students % 10 === 1 && students % 100 !== 11 ? 'Отримає' : 'Отримають'} ${phrase}`;
}
