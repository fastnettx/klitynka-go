// Package courses — дії над курсами: курс, персонал, теми, групи, запрошення, вступ,
// учні й нотатки. Поведінка й тексти відмов — як у PHP-версії (сервіси розділів 3–4).
package courses

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"regexp"
	"strings"

	"go.laravel.com/db"
)

// codeAlphabet — без 0/O й 1/I/L, щоб код не плутали, диктуючи чи переписуючи.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

const (
	groupCodeLength  = 6
	inviteCodeLength = 8
	codeAttempts     = 10
)

// errNoUniqueCode — після десяти збігів поспіль щось не так; 500, як у PHP.
var errNoUniqueCode = errors.New("could not generate a unique join code")

// generateCode дає код, якого ще немає ні серед кодів груп, ні серед запрошень:
// учень вводить будь-який із них в одне поле.
func generateCode(ctx context.Context, length int) (string, error) {
	for range codeAttempts {
		code, err := randomCode(length)
		if err != nil {
			return "", err
		}

		taken, err := db.Table("study_groups").WhereEq("invite_code", code).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			taken, err = db.Table("course_invites").WhereEq("code", code).Exists(ctx)
			if err != nil {
				return "", err
			}
		}
		if !taken {
			return code, nil
		}
	}

	return "", errNoUniqueCode
}

// RandomCode — випадковий код з алфавіту без схожих символів; унікальність перевіряє
// той, хто його видає (коди груп і запрошень — тут, код для батьків — actions/parents).
func RandomCode(length int) (string, error) {
	return randomCode(length)
}

func randomCode(length int) (string, error) {
	var code strings.Builder
	limit := big.NewInt(int64(len(codeAlphabet)))
	for range length {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		code.WriteByte(codeAlphabet[n.Int64()])
	}

	return code.String(), nil
}

var codeSeparators = regexp.MustCompile(`[\s\-]+`)

// NormalizeCode прибирає пробіли й дефіси та переводить у верхній регістр:
// « k7m-2qx » → «K7M2QX».
func NormalizeCode(code string) string {
	return strings.ToUpper(codeSeparators.ReplaceAllString(code, ""))
}
