package jobs

import "app/actions/gradebook"

// All — типи завдань черги, щоб воркер знайшов тип за назвою. Завдання може жити поруч
// із дією, що його ставить (gradebook.RecalculateCourseGrades), — так без циклу імпортів.
var All = []any{
	gradebook.RecalculateCourseGrades{},
}
