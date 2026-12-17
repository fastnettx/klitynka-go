import { describe, expect, it } from 'vite-plus/test';
import {
    FALLBACK_MESSAGE,
    translateError,
    translateFieldErrors,
    translateFormErrors,
    translateMessage,
} from './errors.uk';

describe('translateMessage', () => {
    it('перекладає точні повідомлення бекенду', () => {
        expect(translateMessage('The provided credentials are incorrect.')).toBe('Неправильна пошта або пароль.');
    });

    it('перекладає шаблони валідації Laravel з будь-якою назвою поля', () => {
        expect(translateMessage('The email field is required.')).toBe('Заповніть це поле.');
        expect(translateMessage('The password confirmation field is required.')).toBe('Заповніть це поле.');
        expect(translateMessage('The password field must be at least 8 characters.')).toBe('Щонайменше 8 символів.');
        expect(translateMessage('The name field must not be greater than 255 characters.')).toBe(
            'Не більше 255 символів.',
        );
    });

    it('розмір файлу показує в мегабайтах', () => {
        expect(translateMessage('The file field must not be greater than 10240 kilobytes.')).toBe(
            'Файл завеликий: не більше 10 МБ.',
        );
    });

    it('зберігає «і ще N», яке Laravel дописує до першої помилки', () => {
        expect(translateMessage('The name field is required. (and 2 more errors)')).toBe('Заповніть це поле. (і ще 2)');
        expect(translateMessage('The name field is required. (and 1 more error)')).toBe('Заповніть це поле. (і ще 1)');
    });

    it('невідоме повідомлення не перекладає', () => {
        expect(translateMessage('Something new happened.')).toBeNull();
        expect(translateMessage('')).toBeNull();
        expect(translateMessage(undefined)).toBeNull();
    });
});

describe('translateError', () => {
    it('без перекладу бере текст за статусом, а не англійську фразу', () => {
        expect(translateError('Something new happened.', 403)).toBe('У вас немає прав на цю дію.');
        expect(translateError(undefined, 500)).toContain('помилка на сервері');
    });

    it('без статусу й перекладу — загальний текст', () => {
        expect(translateError('Weird', undefined)).toBe(FALLBACK_MESSAGE);
    });

    it('помилка мережі зрозуміла людині', () => {
        expect(translateError('Failed to fetch')).toContain('Немає звʼязку з сервером');
    });
});

describe('translateFieldErrors', () => {
    it('перекладає кожне повідомлення кожного поля', () => {
        expect(
            translateFieldErrors({
                email: ['The email field must be a valid email address.'],
                password: ['The password field confirmation does not match.', 'Unknown rule text'],
            }),
        ).toEqual({
            email: ['Введіть пошту у форматі name@example.com.'],
            password: ['Паролі не збігаються.', 'Перевірте поля форми.'],
        });
    });

    it('приймає одиничний рядок замість масиву', () => {
        expect(
            translateFieldErrors({ topic: 'Move the assignments of this topic to another topic before deleting it.' }),
        ).toEqual({
            topic: ['У темі є завдання. Перенесіть їх в іншу тему, потім видаляйте цю.'],
        });
    });

    it('порожні помилки — порожній обʼєкт', () => {
        expect(translateFieldErrors(undefined)).toEqual({});
    });
});

describe('translateFormErrors', () => {
    it('перекладає помилки useForm: тексти правил і коди Go-бекенду', () => {
        expect(
            translateFormErrors({
                email: 'The email field must be a valid email address.',
                name: 'required',
                google: 'google_last_login_method',
                photo: 'unknown_code',
            }),
        ).toEqual({
            email: 'Введіть пошту у форматі name@example.com.',
            name: 'Заповніть це поле.',
            google: 'Спершу задайте пароль — інакше увійти в акаунт буде нічим.',
            photo: 'Перевірте поля форми.',
        });
    });

    it('коди не плутаються з властивостями обʼєкта', () => {
        expect(translateMessage('constructor')).toBeNull();
    });

    it('порожні помилки пропускає', () => {
        expect(translateFormErrors({ email: '' })).toEqual({});
        expect(translateFormErrors(undefined)).toEqual({});
    });
});

describe('повідомлення Laravel Go для G2', () => {
    it('поточний пароль: неправильний і зайвий', () => {
        expect(translateMessage('The password is incorrect.')).toBe('Неправильний пароль.');
        expect(translateMessage('The current password field is prohibited.')).toBe('Поточний пароль тут не потрібен.');
    });

    it('вбудований ліміт входу з кількістю секунд', () => {
        expect(translateMessage('Too many login attempts. Please try again in 42 seconds.')).toBe(
            'Забагато спроб входу. Спробуйте ще раз через 42 с.',
        );
    });

    it('повтор предмета й задовгий пароль', () => {
        expect(translateMessage('The subjects.1 field has a duplicate value.')).toBe(
            'Значення не повинні повторюватися.',
        );
        expect(translateMessage('The password field must not be greater than 72 bytes.')).toBe(
            'Пароль задовгий: не більше 72 байтів.',
        );
    });
});
