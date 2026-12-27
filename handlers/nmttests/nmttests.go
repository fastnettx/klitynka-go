// Package nmttests — розділ «Підготовка до НМТ» (G14): список опублікованих тестів і
// сторінка тесту. Розділ відкритий і гостю: ключ його спроб живе в куці, а самі спроби
// переходять в акаунт після входу учнем (ClaimGuest).
package nmttests

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/models"
	"app/policies"
)

// Ключ гостя живе у власній (зашифрованій) куці, а не в сесії: та згасає за дві години
// простою, а тест без таймера можна продовжити й завтра.
const (
	guestCookie   = "nmt_guest"
	guestLifetime = 30 * 24 * time.Hour
)

// Visitor — хто відкрив розділ.
type Visitor struct {
	nmt.Owner
	// CanTake — проходити тест може учень або гість; решта лише дивиться опис.
	CanTake bool
}

// VisitorOf читає ролі того, хто увійшов, і ключ гостя з куки.
func VisitorOf(r *web.Request) (Visitor, error) {
	visitor := Visitor{Owner: nmt.Owner{GuestKey: r.CookieValue(guestCookie)}}
	user := models.CurrentUser(r)
	if user == nil {
		visitor.CanTake = true
		return visitor, nil
	}

	viewer, err := policies.LoadPuzzleViewer(r, user.ID)
	visitor.UserID, visitor.CanTake = user.ID, viewer.Solver

	return visitor, err
}

// HasHistory — чи відкрита людині сторінка «Мої спроби»: лише учневі, який увійшов.
func (v *Visitor) HasHistory() bool { return v.UserID != 0 && v.CanTake }

// EnsureKey дає гостю ключ перед першою спробою.
func (v *Visitor) EnsureKey() {
	if v.UserID == 0 && v.GuestKey == "" {
		v.GuestKey = str.Random(40)
	}
}

// Remember кладе ключ гостя в куку відповіді; кожна нова спроба продовжує її строк.
func (v *Visitor) Remember(response *web.Response) *web.Response {
	if v.UserID != 0 {
		return response
	}

	return response.WithCookie(cookie.New(guestCookie, v.GuestKey, guestLifetime))
}

// Index — тести за роками й темами.
func Index(r *web.Request) *web.Response {
	visitor, err := VisitorOf(r)
	if err != nil {
		return web.Fail(err)
	}
	tests, err := nmt.Index(r, visitor.Owner)
	if err != nil {
		return web.Fail(err)
	}

	calculator, err := nmt.HasCoefficients(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Nmt/Index", inertia.Props{
		"tests":      tests,
		"can":        map[string]bool{"history": visitor.HasHistory()},
		"guest":      visitor.UserID == 0,
		"calculator": calculator,
	})
}

// Find — опублікований тест із {test}; неопублікований — 404, ніби його немає.
func Find(r *web.Request) (*nmt.Card, Visitor, error) {
	visitor, err := VisitorOf(r)
	if err != nil {
		return nil, visitor, err
	}
	notFound := &web.Error{Status: http.StatusNotFound}
	id, err := strconv.ParseInt(r.PathValue("test"), 10, 64)
	if err != nil {
		return nil, visitor, notFound
	}
	test, err := nmt.Show(r, visitor.Owner, id)
	if err == nil && test == nil {
		err = notFound
	}

	return test, visitor, err
}

// Show — опис тесту й кнопка «Почати».
func Show(r *web.Request) *web.Response {
	test, visitor, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{
		Title: test.Title + " — підготовка до НМТ з математики",
		Description: fmt.Sprintf("Тест з математики онлайн без реєстрації. Завдань: %d, хвилин: %d. Результат — одразу після завершення.",
			test.Problems, test.DurationMinutes),
	})

	return inertia.Render("Nmt/Test", inertia.Props{
		"test":  test,
		"can":   map[string]bool{"take": visitor.CanTake},
		"guest": visitor.UserID == 0,
	})
}

// Enabled закриває розділ, доки адміністратор його не ввімкнув: 404 усім.
type Enabled struct{}

func (Enabled) Handle(r *web.Request, next web.Next) *web.Response {
	enabled, err := nmt.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}

	return next(r)
}

// ClaimGuest переносить спроби гостя в акаунт, щойно він відкриває сторінку вже учнем, —
// за тими самими правилами, що й зірки головоломок: акаунт без ролі чекає, викладачеві
// й адміністратору спроби не потрібні.
type ClaimGuest struct{}

func (ClaimGuest) Handle(r *web.Request, next web.Next) *web.Response {
	key := r.CookieValue(guestCookie)
	user := models.CurrentUser(r)
	if key == "" || user == nil || r.Method != http.MethodGet {
		return next(r)
	}

	viewer, err := policies.LoadPuzzleViewer(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !viewer.Solver && !viewer.Staff {
		return next(r)
	}
	if viewer.Solver {
		claimed, err := nmt.Claim(r, user.ID, key)
		if err != nil {
			return web.Fail(err)
		}
		if claimed > 0 {
			inertia.Flash(r, "toast", "Тести НМТ, які ви проходили до входу, збережено в акаунті.")
		}
	}

	return next(r).WithoutCookie(guestCookie)
}
