import { describe, expect, it } from 'vite-plus/test';
import { hasErrorsFor } from './formErrors';

describe('hasErrorsFor', () => {
    it('бачить помилку поля, яке форма показує', () => {
        expect(hasErrorsFor({ email: ['Заповніть це поле.'] }, ['email', 'role'])).toBe(true);
    });

    it('не рахує помилку під ключем, якого у формі немає', () => {
        expect(hasErrorsFor({ status: ['Спершу перенесіть курс в архів.'] }, ['name', 'description'])).toBe(false);
    });

    it('ігнорує поля, помилку яких уже прибрали', () => {
        expect(hasErrorsFor({ email: undefined }, ['email'])).toBe(false);
        expect(hasErrorsFor(undefined, ['email'])).toBe(false);
    });
});
