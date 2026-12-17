// Package users — дії з акаунтом: реєстрація, підтвердження пошти, онбординг, профіль.
package users

import (
	"context"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
)

// VerificationLinkLifetime — скільки живе посилання з листа.
const VerificationLinkLifetime = 60 * time.Minute

// Результат переходу за посиланням: сторінка /email/verified показує текст для кожного.
const (
	Verified        = "verified"
	AlreadyVerified = "already"
	InvalidLink     = "invalid"
)

// SendVerificationLink ставить у чергу лист із підписаним посиланням.
// Посилання працює й без входу: людина часто відкриває лист на іншому пристрої.
func SendVerificationLink(ctx context.Context, user *models.User) error {
	link, err := urls.TemporarySignedRoute(ctx, "verification.verify", VerificationLinkLifetime,
		"id", user.ID, "hash", emailHash(user.Email))
	if err != nil {
		return err
	}

	return mail.To(user).Queue(ctx, mails.VerifyEmail{URL: link})
}

// ResendVerificationLink — новий лист, якщо адреса зареєстрована, активна й ще не
// підтверджена. Відповідь для людини однакова в усіх випадках.
func ResendVerificationLink(ctx context.Context, email string) error {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !user.IsActive || user.HasVerifiedEmail() {
		return nil
	}

	return SendVerificationLink(ctx, &user)
}

// VerifyEmail підтверджує пошту за посиланням. Підпис перевіряє обробник; тут — що
// посилання видано саме цьому користувачеві на його нинішню адресу.
func VerifyEmail(ctx context.Context, userID int64, hash string) (string, error) {
	user, err := model.Find[models.User](ctx, userID)
	if db.IsNotFound(err) {
		return InvalidLink, nil
	}
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare([]byte(emailHash(user.Email)), []byte(hash)) != 1 {
		return InvalidLink, nil
	}
	if user.HasVerifiedEmail() {
		return AlreadyVerified, nil
	}

	if err := model.Update(ctx, &user, db.Values{"email_verified_at": date.Now(ctx)}); err != nil {
		return "", err
	}

	return Verified, nil
}

// emailHash — sha1 пошти, як у посиланнях Laravel: після зміни адреси старе посилання не діє.
func emailHash(email string) string {
	sum := sha1.Sum([]byte(email))

	return hex.EncodeToString(sum[:])
}
