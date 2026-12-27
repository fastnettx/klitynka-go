import { describe, expect, it } from 'vitest';
import { isSame, moveItem, toItem, toPayload, totalPoints } from '@/pages/Admin/Nmt/partials/composition';

const items = [
    { id: 1, points: 1, nmt_topic_id: 5, title: 'А' },
    { id: 2, points: '3', nmt_topic_id: null, title: 'Б' },
];

describe('склад тесту НМТ', () => {
    it('переставляє сусідні задачі й не виходить за край', () => {
        expect(moveItem(items, 0, 1).map((item) => item.id)).toEqual([2, 1]);
        expect(moveItem(items, 0, -1)).toBe(items);
        expect(moveItem(items, 1, 1)).toBe(items);
    });

    it('рахує суму, коли бали ще набирають', () => {
        expect(totalPoints(items)).toBe(4);
        expect(totalPoints([{ points: '' }, { points: 2 }])).toBe(2);
    });

    it('порівнює лише те, що зберігається', () => {
        expect(
            isSame(items, [
                { ...items[0], title: 'Інша' },
                { ...items[1], points: 3 },
            ]),
        ).toBe(true);
        expect(isSame(items, moveItem(items, 0, 1))).toBe(false);
        expect(toPayload(items)[1]).toEqual({ id: 2, points: 3, nmt_topic_id: null });
    });

    it('нова задача бере свою тему або тему тематичного тесту', () => {
        const topicTest = { kind: 'topic', nmt_topic_id: 7 };

        expect(toItem({ id: 3, points: 50, nmt_topic_id: null }, topicTest, 20)).toMatchObject({
            points: '20',
            nmt_topic_id: 7,
        });
        expect(toItem({ id: 3, points: 1, nmt_topic_id: 5 }, topicTest, 20).nmt_topic_id).toBe(5);
        expect(toItem({ id: 3, points: 1, nmt_topic_id: null }, { kind: 'full' }, 20).nmt_topic_id).toBeNull();
    });
});
