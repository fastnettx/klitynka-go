import { describe, expect, it } from 'vite-plus/test';
import {
    describeNotification,
    emailSettingsOf,
    NOTIFICATION_EVENTS,
    notificationEventsFor,
    unreadLabel,
} from './notifications';

const context = {
    course: { id: 4, title: 'Алгебра 8' },
    assignment: { id: 9, title: 'Системи рівнянь', due_at: null },
};

const notification = (event, data) => ({
    id: 'n1',
    event,
    data: { ...context, ...data },
    read_at: null,
    created_at: '2026-12-07T10:00:00Z',
});

describe('describeNotification', () => {
    it('учень іде до своєї здачі, викладач — на екран перевірки', () => {
        expect(
            describeNotification(notification('comment_added', { submission_id: 12, audience: 'student' })).link,
        ).toBe('/submissions/12');
        expect(describeNotification(notification('comment_added', { submission_id: 12, audience: 'staff' })).link).toBe(
            '/review/12',
        );
    });

    it('без здачі веде на курс', () => {
        expect(
            describeNotification(notification('assignment_issued', { submission_id: null, audience: 'student' })).link,
        ).toBe('/courses/4');
    });

    it('коментар показує автора й уривок', () => {
        const view = describeNotification(
            notification('comment_added', {
                submission_id: 1,
                audience: 'staff',
                author: { id: 3, name: 'Ірина Бондар' },
                excerpt: 'Не розумію другий крок',
            }),
        );

        expect(view.title).toBe('Новий коментар');
        expect(view.assignment).toBe('Системи рівнянь');
        expect(view.course).toBe('Алгебра 8');
        expect(view.detail).toBe('Ірина Бондар: Не розумію другий крок');
    });

    it('повернення називає нову спробу, оцінка несе бали й відсоток', () => {
        expect(
            describeNotification(notification('submission_returned', { submission_id: 2, attempt: 2 })).detail,
        ).toMatch(/другу спробу/);

        const graded = describeNotification(
            notification('submission_graded', {
                submission_id: 2,
                grade_12: 9,
                percent: 77.8,
                score: 14,
                max_score: 18,
            }),
        );

        expect(graded.grade).toEqual({ grade: 9, percent: 77.8, score: 14, maxScore: 18 });
    });

    it('без дедлайну так і каже, невідома подія не ламає список', () => {
        expect(describeNotification(notification('assignment_issued', {})).detail).toBe('Без дедлайну.');
        expect(describeNotification({ id: 'x', event: 'something_new', data: {} })).toMatchObject({
            title: 'Сповіщення',
            link: null,
        });
    });
});

describe('emailSettingsOf', () => {
    it('усе, що не вимкнено явно, увімкнено', () => {
        const settings = emailSettingsOf({ email_notifications: { deadline_soon: false } });

        expect(Object.keys(settings)).toEqual(NOTIFICATION_EVENTS.map((event) => event.id));
        expect(settings.deadline_soon).toBe(false);
        expect(settings.comment_added).toBe(true);
        expect(Object.values(emailSettingsOf({})).every(Boolean)).toBe(true);
    });
});

describe('notificationEventsFor', () => {
    const ids = (roles) => notificationEventsFor({ roles: roles.map((name) => ({ name })) }).map((event) => event.id);

    it('учню — події навчання й привʼязка батьків, батькам — лише тижневий лист', () => {
        expect(ids(['student'])).toEqual([
            'assignment_issued',
            'deadline_soon',
            'submission_returned',
            'submission_graded',
            'comment_added',
            'message_received',
            'parent_linked',
        ]);
        expect(ids(['parent'])).toEqual(['weekly_digest']);
        expect(ids(['teacher'])).toEqual([
            'assignment_issued',
            'deadline_soon',
            'submission_returned',
            'submission_graded',
            'comment_added',
            'message_received',
        ]);
    });

    it('кілька ролей — події кожної з них', () => {
        const general = [
            'assignment_issued',
            'deadline_soon',
            'submission_returned',
            'submission_graded',
            'comment_added',
            'message_received',
        ];
        expect(ids(['teacher', 'parent'])).toEqual([...general, 'weekly_digest']);
        expect(ids(['student', 'parent'])).toEqual([...general, 'parent_linked', 'weekly_digest']);
    });
});

describe('describeNotification — батьки', () => {
    it('привʼязку батьків видно з іменем і поштою, посилання — у профіль', () => {
        const view = describeNotification({
            id: 'n2',
            event: 'parent_linked',
            data: { event: 'parent_linked', parent: { id: 3, name: 'Ірина Коваль', email: 'iryna@example.com' } },
            read_at: null,
            created_at: '2026-12-07T10:00:00Z',
        });

        expect(view.title).toBe('Привʼязано батьків');
        expect(view.detail).toBe('Ірина Коваль (iryna@example.com) тепер бачить ваші оцінки й роботи.');
        expect(view.link).toBe('/profile#parents');
        expect(view.assignment).toBe('');
    });
});

describe('unreadLabel', () => {
    it('узгоджує число', () => {
        expect(unreadLabel(1)).toBe('1 непрочитане');
        expect(unreadLabel(3)).toBe('3 непрочитані');
        expect(unreadLabel(11)).toBe('11 непрочитаних');
    });
});
