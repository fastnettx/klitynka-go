package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions/nmt"
	"app/actions/parents"
	"app/actions/puzzles"
	"app/actions/submissions"
	"app/models"
)

// Show — домашній екран. todo — «Сьогодні» учня: лише його власні здачі; у
// викладача чи батьків списки порожні. teaching — головна викладача (черга
// перевірки, дедлайни, боржники) з активних курсів, де людина викладач чи асистент;
// в учня — нулі й порожні списки. children і parent — кабінет батьків (діти, обрані
// з `?child=&course=` дитина й курс, її прогрес). Який вигляд показати, вирішує
// сторінка за роллю. puzzles — блок «Цікаві задачі» учня: зірки й найновіша
// нерозвʼязана головоломка; child_puzzles — зірки й відзнаки обраної дитини для батьків;
// child_nmt — її останні спроби тестів НМТ.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	todo, err := submissions.TodoFor(r, user)
	if err != nil {
		return web.Fail(err)
	}
	teaching, err := submissions.TeachingOverview(r, user)
	if err != nil {
		return web.Fail(err)
	}

	// Кабінет батьків — лише для ролі батьків; в інших children порожній, parent — null.
	var children []parents.Child
	var parent *parents.ParentView
	isParent, err := access.HasRole(r, user.ID, access.Parent)
	if err != nil {
		return web.Fail(err)
	}
	if isParent {
		query := r.URL.Query()
		list, view, err := parents.Home(r, user.ID, query.Get("child"), query.Get("course"))
		if err != nil {
			return web.Fail(err)
		}
		children, parent = list, &view
	}

	// Вимкнений розділ не показує ні зірок дитини, ні блоку на головній учня.
	puzzlesOn, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}

	var childPuzzles *puzzles.Summary
	if puzzlesOn && parent != nil && parent.Child != nil {
		summary, err := puzzles.SummaryOf(r, *parent.Child)
		if err != nil {
			return web.Fail(err)
		}
		childPuzzles = &summary
	}

	var childNmt []nmt.HistoryItem
	if parent != nil && parent.Child != nil {
		if childNmt, err = nmt.RecentOf(r, *parent.Child); err != nil {
			return web.Fail(err)
		}
	}

	var mine *puzzleBlock
	isStudent, err := access.HasRole(r, user.ID, access.Student)
	if err != nil {
		return web.Fail(err)
	}
	if puzzlesOn && isStudent {
		summary, err := puzzles.SummaryOf(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		next, err := puzzles.NextUnsolved(r, user.ID, 0)
		if err != nil {
			return web.Fail(err)
		}
		mine = &puzzleBlock{Stars: summary.Stars, Solved: summary.Solved, Next: next}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"todo": todo, "teaching": teaching, "children": children, "parent": parent,
		"puzzles": mine, "child_puzzles": childPuzzles, "child_nmt": childNmt,
	})
}

// puzzleBlock — «Цікаві задачі» на головній учня.
type puzzleBlock struct {
	Stars  int           `json:"stars"`
	Solved int           `json:"solved"`
	Next   *puzzles.Card `json:"next"`
}
