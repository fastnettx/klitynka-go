/** Склад тесту: чиста логіка складача. */

/** Перенести задачу на одне місце вгору (-1) чи вниз (+1); за край — без змін. */
export function moveItem(items, index, step) {
    const target = index + step;

    if (target < 0 || target >= items.length) {
        return items;
    }

    const next = [...items];
    [next[index], next[target]] = [next[target], next[index]];

    return next;
}

/** Задача банку → рядок тесту: тема задачі або, для тематичного тесту, тема тесту. */
export function toItem(problem, test, maxPoints) {
    return {
        ...problem,
        points: String(Math.min(problem.points, maxPoints)),
        nmt_topic_id: problem.nmt_topic_id ?? (test.kind === 'topic' ? test.nmt_topic_id : null),
    };
}

export function totalPoints(items) {
    return items.reduce((sum, item) => sum + (Number(item.points) || 0), 0);
}

export function toPayload(items) {
    return items.map((item) => ({
        id: item.id,
        points: Number(item.points) || 0,
        nmt_topic_id: item.nmt_topic_id ?? null,
    }));
}

export function isSame(a, b) {
    return JSON.stringify(toPayload(a)) === JSON.stringify(toPayload(b));
}
