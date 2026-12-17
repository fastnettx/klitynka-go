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

describe('повідомлення курсів, груп, запрошень і вступу (G3)', () => {
    // Таблиця з PHP-версії: точний збіг англійського тексту бекенду.
    const PAIRS = [
        ['This action is unauthorized.', 'У вас немає прав на цю дію.'],
        ['Too Many Attempts.', 'Забагато спроб. Зачекайте хвилину й спробуйте ще раз.'],
        ['Not Found', 'Не знайдено. Можливо, це видалили.'],
        ['Archive the course before deleting it.', 'Спершу перенесіть курс в архів, потім видаляйте.'],
        ['This person is already a member of the course.', 'Ця людина вже є в курсі.'],
        [
            'Nobody with this email is registered yet.',
            'Людини з такою поштою ще немає в «Клітинці». Попросіть її спершу зареєструватися.',
        ],
        [
            'Only a confirmed teacher account can be an assistant.',
            'Асистентом може бути лише підтверджений викладач. Перевірте пошту або попросіть людину подати заявку викладача.',
        ],
        ['Only an assistant can be limited to groups.', 'Обмежити групами можна лише асистента.'],
        ['Choose groups of this course.', 'Оберіть групи цього курсу.'],
        [
            'The course teacher cannot be changed or removed here.',
            'Викладача курсу тут не змінити. Передати курс може адміністратор.',
        ],
        ['A group with this name already exists in the course.', 'Група з такою назвою в курсі вже є.'],
        ['The group is already archived.', 'Група вже в архіві.'],
        ['Choose another active group of this course.', 'Оберіть іншу активну групу цього курсу.'],
        [
            'Archive the group instead: it still has students.',
            'У групі є учні, тож видалити її не можна. Перенесіть групу в архів.',
        ],
        [
            'An assistant is limited to this group. Change their access first.',
            'До цієї групи привʼязаний асистент. Спершу змініть його доступ на вкладці «Викладачі».',
        ],
        ['Choose an active group of this course.', 'Оберіть активну групу цього курсу.'],
        ['This invite has already been used.', 'Цим запрошенням уже скористалися — відкликати його не можна.'],
        ['Only student accounts can join a course.', 'Приєднатися до курсу можна лише з акаунта учня.'],
        ['This code does not work. Check it with your teacher.', 'Цей код не підходить. Перевірте його у викладача.'],
        ['This course is archived. Ask your teacher.', 'Цей курс уже в архіві. Зверніться до викладача.'],
        [
            'This invite has already been used. Ask your teacher for a new one.',
            'Цим запрошенням уже скористалися. Попросіть у викладача нове.',
        ],
        [
            'This invite has expired. Ask your teacher for a new one.',
            'Термін запрошення минув. Попросіть у викладача нове.',
        ],
        [
            'This invite was issued for another account.',
            'Це запрошення видане для іншої пошти. Увійдіть під нею або попросіть у викладача нове.',
        ],
        ['You are already in this course.', 'Ви вже в цьому курсі.'],
        [
            'The list must contain every topic of this course exactly once.',
            'Список тем застарів. Оновіть сторінку й спробуйте ще раз.',
        ],
        [
            'Move the assignments of this topic to another topic before deleting it.',
            'У темі є завдання. Перенесіть їх в іншу тему, потім видаляйте цю.',
        ],
        ['You cannot delete your own account.', 'Свій акаунт видалити не можна.'],
        [
            'This user teaches active courses. Archive them or deactivate the account instead.',
            'Цей користувач викладає в активних курсах. Перенесіть їх в архів або вимкніть акаунт.',
        ],
        ['You cannot deactivate your own account.', 'Свій акаунт вимкнути не можна.'],
    ];

    it.each(PAIRS)('%s', (english, ukrainian) => {
        expect(translateMessage(english)).toBe(ukrainian);
    });
});
