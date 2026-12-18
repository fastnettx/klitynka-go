package jobs

import (
	"app/actions/gradebook"
	"app/actions/notify"
)

// All — типи завдань черги, щоб воркер знайшов тип за назвою. Завдання може жити поруч
// із дією, що його ставить (gradebook.RecalculateCourseGrades), — так без циклу імпортів.
var All = []any{
	gradebook.RecalculateCourseGrades{},
	notify.SendDeadlineSoon{},
	notify.SendParentDigest{},
}
