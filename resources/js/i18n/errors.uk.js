/**
 * Повідомлення бекенду українською.
 *
 * Бекенд відповідає англійською (APP_LOCALE=en), а в інтерфейсі англійських
 * текстів бути не повинно. Переклад робить apiClient для `message` і для
 * кожного повідомлення в `errors`, тому компоненти показують готовий текст.
 *
 * Порядок пошуку: точний збіг → шаблон → загальний текст за HTTP-статусом.
 * Помилка під полем стоїть поруч із його підписом, тому назву поля в
 * перекладі не повторюємо: «Заповніть це поле», а не «Поле email обовʼязкове».
 *
 * Go-бекенд віддає в `errors` Inertia рядок на поле: або текст правила
 * валідації («The email field is required.»), або код бізнес-помилки з
 * `web.Invalid` («google_last_login_method»). Коди перекладає `CODES`.
 *
 * Додаєте на бекенді нове повідомлення чи код — додайте переклад сюди.
 */

import { GOOGLE_AUTH_ERRORS } from '../constants/googleAuthErrors';
import { formatDayMonth } from '../utils/formatDate';

const EXACT = {
    // Головоломки й бонусні заняття (G10)
    'Enter an answer.': 'Введіть відповідь.',
    'Wait a little before the next attempt.': 'Зачекайте пів хвилини перед наступною спробою.',
    'This attempt is already finished.': 'Цей тест уже завершено.',
    'The time is up.': 'Час вийшов.',
    'This test is no longer available.': 'Цей тест зараз недоступний.',
    'This puzzle is no longer available.': 'Цю головоломку сховано — відповісти вже не можна.',
    'A puzzle must be checked automatically.': 'Головоломку має перевіряти система: оберіть число, вираз або варіанти.',
    'A published puzzle cannot become a draft again.': 'Опубліковану головоломку не можна повернути в чернетки.',
    'Publish the puzzle first or delete the draft.': 'Спершу опублікуйте головоломку або видаліть чернетку.',
    'Only a draft can be deleted. Archive the puzzle instead.':
        'Видалити можна лише чернетку. Опубліковану сховайте в архів.',
    'A puzzle can have at most 3 images.': 'У головоломці може бути щонайбільше 3 малюнки.',
    'This image does not belong to the puzzle.': 'Цей малюнок не належить до головоломки.',
    'Enter 0 to turn the bonus off, or a number from 5 to 10000.':
        'Введіть 0, щоб вимкнути бонус, або число від 5 до 10000.',

    // Автентифікація
    'The provided credentials are incorrect.': 'Неправильна пошта або пароль.',
    'This account has been deactivated.': 'Цей акаунт вимкнено. Зверніться до адміністратора.',
    'Unauthenticated.': 'Сесія закінчилася. Увійдіть знову.',
    'Session expired.': 'Сесія закінчилася. Увійдіть знову.',
    'Logged out.': 'Ви вийшли.',
    'Your email address is not verified.': 'Спершу підтвердьте пошту — посилання в листі, який ми надіслали.',
    'Registered. Check your email to confirm the address.': 'Готово! Перевірте пошту й підтвердьте адресу.',
    'If the address is registered and not yet confirmed, we have sent a new email.':
        'Якщо адреса зареєстрована й ще не підтверджена, ми надіслали новий лист.',
    'If the address is registered, we have sent a reset link.':
        'Якщо адреса зареєстрована, ми надіслали посилання для зміни пароля.',
    'Password changed. You can sign in now.': 'Пароль змінено. Тепер можна увійти.',
    'The sign-in code is invalid or has expired.': 'Посилання для входу застаріло. Спробуйте увійти ще раз.',
    'This password reset token is invalid.': 'Посилання для зміни пароля застаріло. Попросіть нове.',
    'Please wait before retrying.': 'Лист щойно надіслано. Зачекайте хвилину.',
    'Set a password before unlinking Google.': 'Спершу задайте пароль — інакше увійти в акаунт буде нічим.',
    'The password is incorrect.': 'Неправильний пароль.',

    // Онбординг і заявки викладачів
    'The role has already been chosen.': 'Роль уже обрано.',
    'You are already a teacher.': 'Ви вже викладач.',
    'Your application is already under review.': 'Ваша заявка вже на розгляді.',
    'There is no application under review.': 'Заявки на розгляді немає.',
    'Only an application under review can be decided.': 'Цю заявку вже розглянуто.',

    // Права і ліміти
    'This action is unauthorized.': 'У вас немає прав на цю дію.',
    Forbidden: 'У вас немає прав на цю дію.',
    'Too Many Attempts.': 'Забагато спроб. Зачекайте хвилину й спробуйте ще раз.',
    'Too many requests today.':
        'Сьогодні з цієї мережі вже надіслали забагато заявок. Спробуйте завтра або напишіть нам напряму.',
    'Not Found': 'Не знайдено. Можливо, це видалили.',
    'Server Error': 'Сталася помилка на сервері. Спробуйте ще раз трохи пізніше.',

    // Користувачі
    'You cannot delete your own account.': 'Свій акаунт видалити не можна.',
    'This user teaches active courses. Archive them or deactivate the account instead.':
        'Цей користувач викладає в активних курсах. Перенесіть їх в архів або вимкніть акаунт.',
    "This user's problems are used in issued assignments. Deactivate the account instead.":
        'Задачі цього користувача є у виданих завданнях. Замість видалення вимкніть акаунт.',
    'You cannot deactivate your own account.': 'Свій акаунт вимкнути не можна.',

    // Курси й учасники
    'Archive the course before deleting it.': 'Спершу перенесіть курс в архів, потім видаляйте.',
    'This person is already a member of the course.': 'Ця людина вже є в курсі.',
    'Nobody with this email is registered yet.':
        'Людини з такою поштою ще немає в «Клітинці». Попросіть її спершу зареєструватися.',
    'Only a confirmed teacher account can be an assistant.':
        'Асистентом може бути лише підтверджений викладач. Перевірте пошту або попросіть людину подати заявку викладача.',
    'Only an assistant can be limited to groups.': 'Обмежити групами можна лише асистента.',
    'Choose groups of this course.': 'Оберіть групи цього курсу.',

    // Групи, учні й запрошення
    'A group with this name already exists in the course.': 'Група з такою назвою в курсі вже є.',
    'The group is already archived.': 'Група вже в архіві.',
    'Choose another active group of this course.': 'Оберіть іншу активну групу цього курсу.',
    'Archive the group instead: it still has students.':
        'У групі є учні, тож видалити її не можна. Перенесіть групу в архів.',
    'An assistant is limited to this group. Change their access first.':
        'До цієї групи привʼязаний асистент. Спершу змініть його доступ на вкладці «Викладачі».',
    'Choose an active group of this course.': 'Оберіть активну групу цього курсу.',
    'This invite has already been used.': 'Цим запрошенням уже скористалися — відкликати його не можна.',

    // Вступ за кодом
    'Only student accounts can join a course.': 'Приєднатися до курсу можна лише з акаунта учня.',
    'This code does not work. Check it with your teacher.': 'Цей код не підходить. Перевірте його у викладача.',
    'This course is archived. Ask your teacher.': 'Цей курс уже в архіві. Зверніться до викладача.',
    'This invite has already been used. Ask your teacher for a new one.':
        'Цим запрошенням уже скористалися. Попросіть у викладача нове.',
    'This invite has expired. Ask your teacher for a new one.': 'Термін запрошення минув. Попросіть у викладача нове.',
    'This invite was issued for another account.':
        'Це запрошення видане для іншої пошти. Увійдіть під нею або попросіть у викладача нове.',
    'You are already in this course.': 'Ви вже в цьому курсі.',
    // Батьки (розділ 11).
    'This code does not work. Ask your child for a new one.':
        'Цей код не підходить. Попросіть дитину створити новий у профілі.',
    'This code has expired. Ask your child for a new one.':
        'Термін дії коду минув. Попросіть дитину створити новий у профілі.',
    'This child is already linked to your account.': 'Цю дитину вже привʼязано до вашого акаунта.',
    'This child already has the maximum number of linked parents.':
        'До дитини вже привʼязано чотири акаунти батьків. Щоб додати ще один, дитина має когось відвʼязати.',
    'You already have the maximum number of linked parents. Unlink someone first.':
        'Привʼязано вже чотири акаунти батьків. Щоб видати новий код, спершу відвʼяжіть когось.',
    'The course teacher cannot be changed or removed here.':
        'Викладача курсу тут не змінити. Передати курс може адміністратор.',

    // Теми
    'The list must contain every topic of this course exactly once.':
        'Список тем застарів. Оновіть сторінку й спробуйте ще раз.',
    'Move the assignments of this topic to another topic before deleting it.':
        'У темі є завдання. Перенесіть їх в іншу тему, потім видаляйте цю.',

    // Банк задач
    'Enter the answer as a number, a decimal or a fraction like 3/4.':
        'Введіть відповідь числом, десятковим дробом або дробом на зразок 3/4.',
    'The allowed error must be zero or a positive number.': 'Похибка — нуль або додатне число.',
    'Enter the correct expression.': 'Введіть правильний вираз.',
    'The expression is too long.': 'Вираз задовгий.',
    'Mark the correct option.': 'Позначте правильний варіант.',
    'Mark at least one correct option.': 'Позначте хоча б один правильний варіант.',
    'Add from 2 to 8 options.': 'Додайте від 2 до 8 варіантів.',
    'Every option needs text.': 'Заповніть кожен варіант.',
    'An option is too long.': 'Варіант задовгий.',
    'Add from 2 to 5 rows.': 'Додайте від 2 до 5 рядків.',
    'Every row needs text.': 'Заповніть кожен рядок.',
    'A row is too long.': 'Рядок задовгий.',
    'Mark the correct option for every row.': 'Вкажіть правильний варіант для кожного рядка.',
    'Options must be different.': 'Варіанти не повинні повторюватися.',
    'The sample answer is too long.': 'Зразок відповіді задовгий.',
    'Use no more than 10 tags.': 'Не більше 10 тегів.',
    'A tag must be at most 30 characters.': 'Тег — не довше 30 символів.',
    'Archive the problem first.': 'Спершу перенесіть задачу в архів, потім видаляйте.',
    'Upload a PNG, JPG or WebP image.': 'Підходять лише малюнки PNG, JPG або WebP.',
    'The image must be at most 5 MB.': 'Малюнок завеликий: не більше 5 МБ.',
    'A problem can have at most 3 images.': 'До задачі можна додати не більше 3 малюнків.',
    'This image does not belong to the problem.': 'Цей малюнок належить іншій задачі.',

    'This problem is used in assignments. Keep it in the archive.':
        'Задача є в завданнях, тож видалити її не можна. Залиште її в архіві.',
    'This problem is already in an issued assignment, so its answer cannot be changed. Duplicate it and change the copy.':
        'Задача вже є у виданому завданні, тож тип і відповідь змінити не можна. Дублюйте її й змініть копію.',

    'This problem is in an NMT test that is published or already taken, so its answer cannot be changed. Duplicate it and change the copy.':
        'Задача є в тесті НМТ, який опубліковано або вже проходили, тож тип і відповідь змінити не можна. Дублюйте її й змініть копію.',
    'This problem is used in an NMT test. Remove it from the test first.':
        'Задача є в тесті НМТ. Спершу приберіть її з тесту.',

    // Підготовка до НМТ (G14)
    'The problems of this user are used in NMT tests. Remove them from the tests first.':
        'Задачі цього користувача є в тестах НМТ. Спершу приберіть їх із тестів.',
    'There is already a topic with this name.': 'Тема з такою назвою вже є.',
    'There are tests on this topic. Delete them first.': 'За цією темою є тести. Спершу видаліть їх.',
    'Write one pair per line: the test score and the result from 100 to 200.':
        'У кожному рядку має бути пара: тестовий бал і бал від 100 до 200.',
    'The scale needs at least two lines.': 'У шкалі має бути щонайменше два рядки.',
    'Test scores must follow one another without gaps or repeats.':
        'Тестові бали мають іти підряд, без пропусків і повторів.',
    'A higher test score cannot give a lower result.': 'Більший тестовий бал не може давати менший результат.',
    'This scale does not fit the published tests of this year: their maximum score is different.':
        'Шкала не підходить опублікованим тестам цього року: у них інший найбільший бал.',
    'Published tests use this scale. Unpublish them first.':
        'Цією шкалою користуються опубліковані тести. Спершу приховайте їх.',
    'Add at least one specialty.': 'Додайте хоча б одну спеціальність.',
    'Name the source of the official problems.': 'Вкажіть джерело офіційних завдань.',
    'Choose the topic of the test.': 'Оберіть тему тесту.',
    'The test is published. Unpublish it to make changes.': 'Тест опубліковано. Щоб змінити його, спершу приховайте.',
    'Students have already taken this test, so it cannot be changed or deleted.':
        'Тест уже проходили, тож змінити або видалити його не можна.',
    'Add active problems with automatic checking from your own bank.':
        'Додавайте активні задачі зі свого банку, які перевіряються автоматично.',
    'One of the topics no longer exists. Reload the page.': 'Однієї з тем уже немає. Оновіть сторінку.',
    'Points for a problem must be from 1 to 20.': 'Бали за задачу — від 1 до 20.',
    'A test can hold at most 50 problems.': 'У тесті може бути не більше 50 задач.',
    'The test has just been changed. Reload the page.': 'Тест щойно змінили. Оновіть сторінку.',
    'Every problem of the test must be checked automatically.':
        'Усі задачі тесту мають перевірятися автоматично: приберіть «Текст» і «Файл».',
    'Add the score scale for the year of the test first.': 'Спершу додайте шкалу балів для року тесту.',
    'The total score of the test must equal the maximum score of the scale.':
        'Сума балів тесту має дорівнювати найбільшому балу шкали.',
    'The file is damaged or is not a test exported from Klitynka.':
        'Файл пошкоджений або це не тест, завантажений із «Клітинки».',
    'The points of a matching problem must be divisible by the number of its rows.':
        'У повному тесті бали за відповідність мають ділитися на кількість рядків: за шкалою рахують лише цілі бали.',
    'The test with its figures is larger than 12 MB, so it could not be imported. Make the figures smaller.':
        'Тест із малюнками більший за 12 МБ, тож імпортувати його не вийде. Зменште малюнки.',
    'The file must be at most 12 MB.': 'Файл завеликий: не більше 12 МБ.',
    'This test is already here. Delete it to import the file again.':
        'Цей тест уже є. Щоб імпортувати файл знову, видаліть його.',
    'The data is damaged.': 'Дані пошкоджено.',

    // Завдання
    'Choose a topic of this course.': 'Оберіть тему цього курсу.',
    'An assignment can hold at most 50 problems.': 'У завданні може бути не більше 50 задач.',
    'Each problem can be added only once.': 'Кожну задачу можна додати лише один раз.',
    'Points for a problem must be from 1 to 100.': 'Бали за задачу — від 1 до 100.',
    'Add active problems from your own bank.': 'Додавайте активні задачі зі свого банку.',
    'Add at least one problem.': 'Додайте хоча б одну задачу.',
    'Choose who gets the assignment.': 'Оберіть, кому видати завдання.',
    'Choose active groups of this course.': 'Оберіть активні групи цього курсу.',
    'Choose students of this course.': 'Оберіть учнів цього курсу.',
    'You can issue assignments only to your groups.': 'Ви можете видавати завдання лише своїм групам.',
    'The deadline has already passed. Choose a later one.': 'Дедлайн уже минув. Оберіть пізніший.',
    'The assignment is already published.': 'Завдання вже видано.',
    'After publishing only the title, instructions, topic and deadline can change.':
        'Після видачі можна змінити лише назву, пояснення, тему й дедлайн.',
    'Recipients cannot be removed after publishing.': 'Після видачі отримувачів можна лише додати, прибрати — ні.',
    'The assignment is closed. Recipients cannot be added.': 'Завдання закрите — нових отримувачів додати не можна.',
    'Only a published assignment can be closed.': 'Закрити можна лише видане завдання.',
    'Only a draft can be deleted. Close a published assignment instead.':
        'Видалити можна лише чернетку. Видане завдання можна закрити.',

    // Здача (розділ 7)
    'The course is archived.': 'Курс в архіві — здавати завдання вже не можна.',
    'The assignment is closed.': 'Завдання закрите — здати його вже не можна.',
    'The work is already submitted.': 'Роботу вже здано, змінити відповіді не можна.',
    'The deadline has passed.': 'Дедлайн минув — здати роботу вже не можна.',
    'This problem is answered with photos.': 'У цій задачі відповідь — фото розвʼязку.',
    'The answer must be text.': 'Відповідь має бути текстом.',
    'The answer is too long.': 'Відповідь задовга.',
    'Choose one of the options.': 'Оберіть один із варіантів.',
    'Choose a photo.': 'Оберіть фото.',
    'Upload a JPG, PNG or WebP photo.': 'Підходять лише фото JPG, PNG або WebP.',
    'The photo must be at most 10 MB.': 'Фото завелике: не більше 10 МБ.',
    'A problem can have at most 5 photos.': 'До задачі можна додати не більше 5 фото.',

    // Перевірка (розділ 8)
    'The course is archived. Its work can no longer be reviewed.': 'Курс в архіві — перевіряти роботи вже не можна.',
    'Only handed-in work can be reviewed.': 'Перевірити можна лише здану роботу.',
    'The assignment is closed. The work cannot be returned.':
        'Завдання закрите — повернути роботу на доопрацювання вже не можна.',
    'No attempts left. The work cannot be returned.': 'Спроби вичерпано — повернути роботу вже не можна.',
    'The student is no longer in the course.': 'Учня вже немає в курсі.',
    'The course is archived. Messages are closed.': 'Курс в архіві — писати в розмову вже не можна.',
    'Write a message or add a photo.': 'Напишіть повідомлення або додайте фото.',
    'A message can be removed within 15 minutes.': 'Видалити повідомлення можна протягом 15 хвилин.',
    'Confirm your email to join a free course.': 'Щоб вступити у відкритий курс, підтвердьте пошту.',
    'This course is archived.': 'Цей курс уже в архіві.',
    'The monthly limit of teacher-checked works is used up. This work has only such problems — hand it in next month.':
        'Ліміт перевірок викладачем цього місяця вичерпано, а в цій роботі всі задачі перевіряє викладач. Здайте її наступного місяця.',
    'The deadline has passed. In a free course late work is not checked by a teacher.':
        'Дедлайн минув. У відкритому курсі роботу, здану після дедлайну, викладач не перевіряє.',
    'Someone has already taken this work.': 'Цю роботу щойно взяв інший викладач.',
    'You already hold 3 works. Check or release one of them first.':
        'Ви вже тримаєте 3 роботи. Спершу перевірте одну з них або поверніть у чергу.',
    'This work is no longer waiting for a check.': 'Ця робота вже не чекає перевірки.',
    'The monthly limit must be between 0 and 30.': 'Ліміт має бути від 0 до 30.',
    'A message can have at most 3 photos.': 'Не більше 3 фото в одному повідомленні.',
    'Give points for every problem that needs review.': 'Поставте бали за всі задачі, які чекають перевірки.',
    'Points cannot exceed the points for the problem.': 'Бал не може бути більшим, ніж коштує задача.',
    'Points cannot be negative.': 'Бал не може бути відʼємним.',
    'Points can have at most two decimals.': 'Бал — не більше двох знаків після коми.',
    'The problem is not in this assignment.': 'Цієї задачі немає в завданні.',
    'Grade 1 must start at 0%.': 'Оцінка 1 має починатися з 0%.',
    'Each higher grade needs a higher minimum percent.': 'Кожна вища оцінка має починатися з вищого відсотка.',
    'The course is archived. Its grading scale can no longer be changed.':
        'Курс в архіві — шкалу оцінок змінити вже не можна.',
    'The course is archived. Comments are closed.': 'Курс в архіві — коментувати вже не можна.',

    // Мережа (тексти помилок fetch у різних браузерах)
    'Failed to fetch': 'Немає звʼязку з сервером. Перевірте інтернет і спробуйте ще раз.',
    'NetworkError when attempting to fetch resource.':
        'Немає звʼязку з сервером. Перевірте інтернет і спробуйте ще раз.',
    'Load failed': 'Немає звʼязку з сервером. Перевірте інтернет і спробуйте ще раз.',
};

/**
 * Коди помилок Go-бекенду: `web.Invalid("поле", "код")` і короткі коди
 * зв'язування вводу (`required`, `email`). Одне поле — одна помилка.
 */
const CODES = {
    ...GOOGLE_AUTH_ERRORS,
    required: 'Заповніть це поле.',
    email: 'Введіть пошту у форматі name@example.com.',
    google_last_login_method: 'Спершу задайте пароль — інакше увійти в акаунт буде нічим.',
    name_reserved: 'Це імʼя зайняте. Оберіть інше.',
};

/**
 * Стандартні повідомлення валідації Laravel. `:attribute` у них — назва поля,
 * тому шаблон ловить будь-яку назву.
 */
const PATTERNS = [
    [
        /^Problem (\d+) in the file: (.+)$/,
        (number, reason) => `Задача ${number} у файлі: ${translateMessage(reason) ?? 'Дані пошкоджено.'}`,
    ],
    [
        /^Line (\d+): write the code, the name and 10 coefficients/,
        (line) =>
            `Рядок ${line}: потрібні код, назва й 10 коефіцієнтів (від 0 до 1) через крапку з комою або табуляцію.`,
    ],
    [/^The .+ field is required\.$/, () => 'Заповніть це поле.'],
    [/^The .+ field must be a valid email address\.$/, () => 'Введіть пошту у форматі name@example.com.'],
    [/^The .+ field must be at least (\d+) characters\.$/, (min) => `Щонайменше ${min} символів.`],
    [/^The .+ field must not be greater than (\d+) characters\.$/, (max) => `Не більше ${max} символів.`],
    [
        /^The .+ field must not be greater than (\d+) kilobytes\.$/,
        (kb) => `Файл завеликий: не більше ${formatSize(kb)}.`,
    ],
    [/^The .+ field must be a file of type: (.+)\.$/, (types) => `Підходять лише файли: ${types}.`],
    [/^The .+ field must be a file\.$/, () => 'Оберіть файл.'],
    [/^The .+ failed to upload\.$/, () => 'Файл не завантажився. Спробуйте ще раз.'],
    [/^The .+ has already been taken\.$/, () => 'Таке значення вже використовується.'],
    [/^The .+ field confirmation does not match\.$/, () => 'Паролі не збігаються.'],
    [/^The .+ field must be a string\.$/, () => 'Введіть текст.'],
    [/^The .+ field must be an integer\.$/, () => 'Введіть ціле число.'],
    [/^The .+ field must be a number\.$/, () => 'Введіть число.'],
    [/^The .+ field must be a valid URL\.$/, () => 'Введіть посилання, наприклад https://example.com.'],
    [/^The .+ field must be a valid date\.$/, () => 'Введіть дату.'],
    [
        /^The .+ field must be between ([\d.]+) and ([\d.]+)\.$/,
        (min, max) => `Від ${min} до ${max}.`.replace(/(\d)\.(\d)/g, '$1,$2'),
    ],
    // Числове `max` (пороги шкали в адмінці: 1–100).
    [/^The .+ field must not be greater than (\d+(?:\.\d+)?)\.$/, (max) => `Не більше ${max.replace('.', ',')}.`],
    [/^The .+ field format is invalid\.$/, () => 'Неправильний формат.'],
    [/^The .+ field must be a date after or equal to .+\.$/, () => 'Дата не може бути раніше за дозволену.'],
    [/^The .+ field must be true or false\.$/, () => 'Оберіть так або ні.'],
    [/^The selected .+ is invalid\.$/, () => 'Оберіть значення зі списку.'],
    [/^The .+ field must be an array\.$/, () => 'Неправильний формат даних.'],
    [/^The .+ field must be a list\.$/, () => 'Неправильний формат даних.'],
    // `rule.Present` у Laravel Go: поле взагалі не надіслали (форма надсилає теги й бали завжди).
    [/^The .+ field must be present\.$/, () => 'Заповніть це поле.'],
    [/^The .+ field has a duplicate value\.$/, () => 'Значення не повинні повторюватися.'],
    // Шкала оцінок: рівно 12 порогів (`size:12`); бал і поріг — не менше нуля.
    [/^The .+ field must contain (\d+) items?\.$/, () => 'Неправильний формат даних.'],
    [/^The .+ field must be at least (\d+(?:\.\d+)?)\.$/, (min) => `Не менше ${min.replace('.', ',')}.`],
    [/^The .+ field must have at least (\d+) items?\.$/, () => 'Оберіть хоча б один варіант.'],
    [/^The .+ field must not have more than (\d+) items?\.$/, (max) => `Не більше ${max}.`],
    [/^The .+ field must not be greater than 72 bytes\.$/, () => 'Пароль задовгий: не більше 72 байтів.'],
    [/^The password may not be longer than 72 bytes\.$/, () => 'Пароль задовгий: не більше 72 байтів.'],
    // `rule.Prohibited` у Laravel Go: поле, якого тут бути не повинно (поточний пароль у
    // Google-користувача без пароля).
    [/^The current password field is prohibited\.$/, () => 'Поточний пароль тут не потрібен.'],
    [/^The .+ field is prohibited\.$/, () => 'Це поле тут не потрібне.'],
    [
        /^The .+ field must (?:contain entries for|only contain the following keys): .+\.$/,
        () => 'Неправильний формат даних.',
    ],
    // Вбудований ліміт входу Laravel Go (`auth` guard з Throttle).
    [
        /^Too many login attempts\. Please try again in (\d+) seconds?\.$/,
        (seconds) => `Забагато спроб входу. Спробуйте ще раз через ${seconds} с.`,
    ],
    [/^No query results for model/, () => 'Не знайдено. Можливо, це видалили.'],
    [
        /^You can apply again after (\d{4}-\d{2}-\d{2})\.$/,
        (date) => `Нову заявку можна подати з ${formatDayMonth(date)}.`,
    ],
];

const BY_STATUS = {
    400: 'Запит не вдався. Оновіть сторінку й спробуйте ще раз.',
    401: 'Сесія закінчилася. Увійдіть знову.',
    403: 'У вас немає прав на цю дію.',
    404: 'Не знайдено. Можливо, це видалили.',
    409: 'Дані вже змінилися. Оновіть сторінку й спробуйте ще раз.',
    413: 'Файл завеликий.',
    419: 'Сторінка застаріла. Оновіть її й спробуйте ще раз.',
    422: 'Перевірте поля форми.',
    429: 'Забагато спроб. Зачекайте хвилину й спробуйте ще раз.',
    500: 'Сталася помилка на сервері. Спробуйте ще раз трохи пізніше.',
    503: 'Сервіс тимчасово недоступний. Спробуйте за кілька хвилин.',
};

export const FALLBACK_MESSAGE = 'Щось пішло не так. Спробуйте ще раз.';

function formatSize(kilobytes) {
    const kb = Number(kilobytes);

    return kb >= 1024 ? `${Math.round(kb / 102.4) / 10} МБ`.replace('.', ',') : `${kb} КБ`;
}

// Laravel дописує до першої помилки «(and 2 more errors)».
const MORE_ERRORS = /\s*\(and (\d+) more errors?\)$/;

function moreErrorsSuffix(count) {
    return ` (і ще ${count})`;
}

const CYRILLIC = /[\u0400-\u04FF]/;

// Лише власні ключі: «constructor» чи «toString» не мають ставати «перекладом».
function lookup(dictionary, key) {
    return Object.hasOwn(dictionary, key) ? dictionary[key] : null;
}

/** Один рядок від бекенду → український текст або null, якщо перекладу немає. */
export function translateMessage(message) {
    if (typeof message !== 'string' || message === '') {
        return null;
    }

    const more = message.match(MORE_ERRORS);
    const base = more ? message.slice(0, more.index) : message;

    let translated = lookup(EXACT, base) ?? lookup(CODES, base);

    if (!translated) {
        for (const [pattern, build] of PATTERNS) {
            const match = base.match(pattern);

            if (match) {
                translated = build(...match.slice(1));
                break;
            }
        }
    }

    // Адмінка (G8) подекуди відповідає вже українською — так, як писала Filament
    // («Ця пошта вже зайнята іншим користувачем.»). Такий текст показуємо як є.
    if (!translated && CYRILLIC.test(base)) {
        translated = base;
    }

    if (!translated) {
        return null;
    }

    return more ? translated + moreErrorsSuffix(more[1]) : translated;
}

/**
 * Повідомлення для людини. Немає перекладу — текст за статусом, а не
 * англійська фраза: краще загальне «Перевірте поля форми», ніж незрозуміле.
 */
export function translateError(message, status) {
    return translateMessage(message) ?? BY_STATUS[status] ?? FALLBACK_MESSAGE;
}

/** `{ email: ['The email field is required.'] }` → те саме українською. */
export function translateFieldErrors(errors) {
    if (!errors || typeof errors !== 'object') {
        return {};
    }

    return Object.fromEntries(
        Object.entries(errors).map(([field, messages]) => [
            field,
            (Array.isArray(messages) ? messages : [messages]).map(
                (message) => translateMessage(message) ?? BY_STATUS[422],
            ),
        ]),
    );
}

/**
 * Помилки `useForm` Inertia (`{ email: 'required' }`) → український текст під
 * кожним полем: `const errors = translateFormErrors(form.errors)`, далі
 * `<Input error={errors.email} />`. Невідома помилка — «Перевірте поля форми»,
 * а не англійська фраза чи сирий код.
 */
export function translateFormErrors(errors) {
    if (!errors || typeof errors !== 'object') {
        return {};
    }

    return Object.fromEntries(
        Object.entries(errors)
            .filter(([, message]) => typeof message === 'string' && message !== '')
            .map(([field, message]) => [field, translateMessage(message) ?? BY_STATUS[422]]),
    );
}
