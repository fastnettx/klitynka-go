// Package limits — обмеження частоти з тими самими числами, що в PHP-версії
// (AppServiceProvider::configureRateLimiting). Лічильник у кожного маршруту свій:
// шість невдалих входів не блокують реєстрацію чи відновлення пароля.
package limits

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"
)

// TooMany — текст відмови, який фронтенд перекладає («Забагато спроб…»).
const TooMany = "Too Many Attempts."

// Auth — форми гостя (реєстрація, вхід, листи): 30 на хвилину з однієї адреси IP.
// Разом із ним обробник рахує 5 на хвилину для пошти — Email.
func Auth(route string) middleware.Throttle {
	return middleware.ThrottlePerMinute(30).WithBucket("auth:" + route)
}

// Browser — переходи браузера (посилання з листа, Google): 30 на хвилину з IP.
func Browser(route string) middleware.Throttle {
	return middleware.ThrottlePerMinute(30).WithBucket("auth-browser:" + route)
}

// Sensitive — чутливі дії користувача (пароль, заявка, Google): 6 на хвилину.
func Sensitive(route string) middleware.Throttle {
	return middleware.ThrottlePerMinute(6).WithBucket("user-sensitive:" + route)
}

// Email рахує спробу для пошти на маршруті: 5 на хвилину. Відмова — помилка під полем
// email, щоб форма показала її, а не сторінку 429.
func Email(r *web.Request, route, email string) error {
	return Attempt(r, route+"|email:"+strings.ToLower(str.ASCII(strings.TrimSpace(email))), "email")
}

// Attempt рахує спробу під ключем: 5 на хвилину; відмова — помилка під полем.
func Attempt(r *web.Request, key, field string) error {
	_, err := rate.Attempt(r, key, rate.PerMinute(5))

	return asField(err, field, TooMany)
}

// Ліміти заявок з лендінгу: 3 на хвилину й 30 на добу з однієї IP.
const (
	lessonRequestsPerMinute = 3
	lessonRequestsPerDay    = 30
)

// LessonRequest рахує заявку з лендінгу. Обидва ліміти — одна спроба: вона йде в обидва
// лічильники або в жоден, тож відмова хвилинного не витрачає денний (як у PHP-версії).
// Денний ліміт має свій текст.
func LessonRequest(r *web.Request) error {
	_, err := rate.Attempt(r, "lesson-requests:"+r.IP(),
		rate.PerMinute(lessonRequestsPerMinute), rate.PerDay(lessonRequestsPerDay))
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok && tooMany.Limit == lessonRequestsPerDay {
		return tooMany.On("form", "Too many requests today.")
	}

	return asField(err, "form", TooMany)
}

// joinsPerMinute — спроби вступу за кодом: перебрати коди так не вийде.
const joinsPerMinute = 10

// Join рахує спробу вступу за кодом: 10 на хвилину на користувача, вдалі й невдалі.
// Рахується до перевірки коду; відмова — помилка під полем code.
func Join(r *web.Request, userID int64) error {
	_, err := rate.Attempt(r, "join|user:"+strconv.FormatInt(userID, 10), rate.PerMinute(joinsPerMinute))

	return asField(err, "code", TooMany)
}

// parentLinksPerMinute — спроби батьків ввести код дитини (ліміт `parent-links` у PHP).
const parentLinksPerMinute = 10

// ParentLinks рахує спробу привʼязати дитину кодом: 10 на хвилину на користувача,
// вдалі й невдалі, — перебрати коди так не вийде. Рахується після перевірки ролі
// (у PHP `can:` стоїть перед `throttle:`) і до перевірки коду; відмова — помилка під
// полем code.
func ParentLinks(r *web.Request, userID int64) error {
	_, err := rate.Attempt(r, "parent-links|user:"+strconv.FormatInt(userID, 10), rate.PerMinute(parentLinksPerMinute))

	return asField(err, "code", TooMany)
}

func asField(err error, field, message string) error {
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On(field, message)
	}

	return err
}

// Answers — автозбереження відповідей: 120 на хвилину на користувача, один лічильник
// на всі здачі й задачі. З запасом на швидкий набір, але без потоку запитів.
func Answers() middleware.Throttle {
	return middleware.ThrottlePerMinute(120).WithBucket("answers")
}

// AnswerPhotos — фото розвʼязку важкі: 20 на хвилину на користувача; зайвий
// десяток за хвилину вже підозрілий.
func AnswerPhotos() middleware.Throttle {
	return middleware.ThrottlePerMinute(20).WithBucket("answer-photos")
}

// Comments — коментарі до здач: 20 на хвилину на користувача, як ліміт `comments`
// у PHP. Розмові досить, а потоку повідомлень — ні.
func Comments() middleware.Throttle {
	return middleware.ThrottlePerMinute(20).WithBucket("comments")
}

// PuzzleAnswers — відповіді на головоломки: 30 на хвилину на користувача. Пауза після
// помилки стримує перебір на одній головоломці, цей ліміт — потік запитів загалом.
func PuzzleAnswers() middleware.Throttle {
	return middleware.ThrottlePerMinute(30).WithBucket("puzzle-answers")
}

// NmtAttempts і NmtAnswers — тести НМТ. Гостей лічимо за адресою IP, а клас у школі сидить
// за однією: тож межі з запасом на 30 учнів, які пишуть тест одночасно.
func NmtAttempts() middleware.Throttle {
	return middleware.ThrottlePerMinute(60).WithBucket("nmt-attempts")
}

func NmtAnswers() middleware.Throttle {
	return middleware.ThrottlePerMinute(600).WithBucket("nmt-answers")
}

// Пауза гостя після неправильної відповіді тримається ще й на сервері, за адресою IP і
// головоломкою: прогрес гостя живе в сесії, і без цього нова сесія (без куки) знімала б
// паузу — головоломку з вибором можна було б вгадати перебором, а зірки перенести в акаунт.

func guestPuzzleKey(r *web.Request, puzzleID int64) string {
	return "puzzle-guest|" + r.IP() + "|" + strconv.FormatInt(puzzleID, 10)
}

// GuestPuzzleWait — чи ще триває пауза після неправильної відповіді гостя з цієї адреси.
func GuestPuzzleWait(r *web.Request, puzzleID int64, cooldown time.Duration) error {
	_, err := rate.Check(r, guestPuzzleKey(r, puzzleID), rate.Per(1, cooldown))

	return asField(err, "value", "Wait a little before the next attempt.")
}

// GuestPuzzleMiss запускає паузу після неправильної відповіді гостя.
func GuestPuzzleMiss(r *web.Request, puzzleID int64, cooldown time.Duration) error {
	return rate.Hit(r, guestPuzzleKey(r, puzzleID), rate.Per(1, cooldown))
}

// Messages — повідомлення в розмовах: 30 на хвилину на користувача. Живій розмові
// досить, потоку — ні.
func Messages() middleware.Throttle {
	return middleware.ThrottlePerMinute(30).WithBucket("messages")
}
