package seeders

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/access"
	"app/actions/assignments"
	"app/models"
	"app/policies"
)

// Демо-дані для ручних перевірок — ті самі акаунти, що в PHP DemoSeeder і README.
// Пароль у всіх `password`. Повторний запуск безпечний: користувачі шукаються за
// поштою, курс створюється один раз, а вже наявне (групи, задачі) не чіпається —
// його могли змінити під час перевірки. Усе в одній транзакції.
//
// Чого ще немає: курсу-журналу з учнями journal1…6 та історією оцінок (з журналом у G6).
const demoPassword = "password"

const (
	demoAdmin     = "admin@klitynka.test"
	demoTeacher   = "teacher@klitynka.test"
	demoAssistant = "assistant@klitynka.test"
	demoParent    = "parent@klitynka.test"
	demoOutsider  = "outsider@klitynka.test"
	demoCourse    = "Алгебра 8 клас (демо)"
)

var demoStudents = []struct{ Email, Name string }{
	{"student1@klitynka.test", "Олена Коваль"},
	{"student2@klitynka.test", "Максим Шевчук"},
	{"student3@klitynka.test", "Ірина Бондар"},
}

// Групи демо-курсу; student3 — індивідуальний.
var demoGroups = []struct {
	Name     string
	Color    models.GroupColor
	Students []string
}{
	{"8-А", models.GroupBlue, []string{"student1@klitynka.test"}},
	{"8-Б", models.GroupGreen, []string{"student2@klitynka.test"}},
}

var demoTopics = []string{"Лінійні рівняння", "Системи рівнянь", "Квадратні корені"}

// Задачі банку демо-викладача: по одній кожного типу, що перевіряється
// автоматично, і одна з розгорнутою відповіддю.
var demoProblems = []struct {
	Title, Statement string
	Type             models.AnswerType
	Spec             map[string]any
	Points           int16
}{
	{"Сума дробів", `Обчисліть $\frac{1}{2} + \frac{1}{4}$.`, models.AnswerNumber, map[string]any{"value": "3/4", "tolerance": 0}, 1},
	// Вираз зараховується за рівносильністю, тож задача — «запишіть», а не «спростіть».
	{"Периметр прямокутника", "Сторони прямокутника дорівнюють $x$ і $x + 3$. Запишіть вираз для його периметра.", models.AnswerExpression, map[string]any{"value": "4x+6"}, 2},
	{"Корені рівняння", "Скільки коренів має рівняння $x^2 + 1 = 0$?", models.AnswerChoice, map[string]any{"options": []string{"Жодного", "Один", "Два"}, "correct": 0}, 1},
	{"Система рівнянь", "Розвʼяжіть систему й поясніть хід розвʼязання:\n\n$$\n\\begin{cases} 2x + y = 7 \\\\ x - y = -1 \\end{cases}\n$$", models.AnswerText, map[string]any{"sample": "x = 2, y = 3"}, 3},
}

func demo(ctx context.Context) error {
	// Адмін із загальновідомим паролем — лише локально. Поза local/testing сидер
	// пропускається, а не падає: `./app db:seed --force` на сервері запускає всі
	// сидери по черзі, і там має пройти лише `permissions` (як PHP DatabaseSeeder).
	if env := config.From(ctx).App.Env; env != config.Local && env != config.Testing {
		fmt.Fprintf(os.Stderr, "demo: пропущено — демо-акаунти лише для local і testing, а APP_ENV=%s\n", env)

		return nil
	}

	if err := access.Seed(ctx); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		password, err := hash.From(ctx).Make(demoPassword)
		if err != nil {
			return err
		}

		user := func(email, name string, role access.Role) (models.User, error) {
			u, err := demoUser(ctx, email, name, password)
			if err != nil {
				return u, err
			}

			return u, access.Sync(ctx, u.ID, []access.Role{role})
		}

		admin, err := user(demoAdmin, "Адміністратор", access.Admin)
		if err != nil {
			return err
		}
		teacher, err := user(demoTeacher, "Наталія Петрівна", access.Teacher)
		if err != nil {
			return err
		}
		// Асистент — це роль у курсі; глобально він підтверджений викладач.
		assistant, err := user(demoAssistant, "Андрій Асистент", access.Teacher)
		if err != nil {
			return err
		}
		parent, err := user(demoParent, "Батьки Олени", access.Parent)
		if err != nil {
			return err
		}
		// Учень, якого немає в жодному курсі.
		if _, err := user(demoOutsider, "Сторонній користувач", access.Student); err != nil {
			return err
		}
		students := make([]models.User, 0, len(demoStudents))
		for _, s := range demoStudents {
			student, err := user(s.Email, s.Name, access.Student)
			if err != nil {
				return err
			}
			students = append(students, student)
		}

		course, err := model.Query[models.Course]().WhereEq("title", demoCourse).First(ctx)
		if db.IsNotFound(err) {
			course, err = createDemoCourse(ctx, teacher, assistant, students)
		}
		if err != nil {
			return err
		}

		// Батьки вже привʼязані до student1: кабінет батьків одразу показує дитину.
		if _, err := db.Exec(ctx,
			`insert into parent_links (parent_id, student_id, confirmed_at, created_at, updated_at)
			 values (?, ?, ?, ?, ?) on conflict (parent_id, student_id) do nothing`,
			parent.ID, students[0].ID, date.Now(ctx), date.Now(ctx), date.Now(ctx)); err != nil {
			return err
		}

		if err := seedDemoGroups(ctx, course); err != nil {
			return err
		}

		if err := seedDemoProblems(ctx, teacher); err != nil {
			return err
		}

		if err := seedDemoAssignments(ctx, course, teacher); err != nil {
			return err
		}

		if err := seedDemoPuzzles(ctx, admin, students); err != nil {
			return err
		}

		return seedDemoNmt(ctx, admin)
	})
}

// demoUser повертає демо-акаунт у стан, який обіцяє README: активний, із
// паролем `password`, підтвердженою поштою й пройденим «Хто ви?».
func demoUser(ctx context.Context, email, name, password string) (models.User, error) {
	now := date.Now(ctx)
	if _, err := db.Exec(ctx,
		`insert into users (name, email, password, is_active, email_verified_at, onboarded_at, created_at, updated_at)
		 values (?, ?, ?, true, ?, ?, ?, ?)
		 on conflict (email) do update set
		   name = excluded.name, password = excluded.password, is_active = true,
		   email_verified_at = coalesce(users.email_verified_at, excluded.email_verified_at),
		   onboarded_at = coalesce(users.onboarded_at, excluded.onboarded_at),
		   updated_at = excluded.updated_at`,
		name, email, password, now, now, now, now); err != nil {
		return models.User{}, err
	}

	return model.Query[models.User]().WhereEq("email", email).First(ctx)
}

func createDemoCourse(ctx context.Context, teacher, assistant models.User, students []models.User) (models.Course, error) {
	course := models.Course{
		Title:       demoCourse,
		Subject:     models.SubjectAlgebra,
		GradeLevel:  new(int16(8)),
		Description: new("Демонстраційний курс для ручних перевірок."),
		TeacherID:   teacher.ID,
		Status:      models.CourseActive,
	}
	if err := model.Create(ctx, &course); err != nil {
		return course, err
	}

	enroll := func(userID int64, role models.EnrollmentRole) error {
		return model.Create(ctx, &models.Enrollment{
			CourseID: course.ID, UserID: userID, Role: role, JoinedAt: date.Now(ctx),
		})
	}
	// Викладач курсу — теж учасник (SyncCourseTeacherService у PHP).
	if err := enroll(teacher.ID, models.EnrollmentTeacher); err != nil {
		return course, err
	}
	// Батьки в курс не записуються: їхній доступ — через parent_links.
	if err := enroll(assistant.ID, models.EnrollmentAssistant); err != nil {
		return course, err
	}
	// У житті учні вступають за кодом; тут записуємо напряму, групи роздає seedDemoGroups.
	for _, s := range students {
		if err := enroll(s.ID, models.EnrollmentStudent); err != nil {
			return course, err
		}
	}

	for i, title := range demoTopics {
		if err := model.Create(ctx, &models.Topic{CourseID: course.ID, Title: title, Position: int32(i + 1)}); err != nil {
			return course, err
		}
	}

	return course, nil
}

// seedDemoGroups створює групи, якщо в курсі їх ще немає.
func seedDemoGroups(ctx context.Context, course models.Course) error {
	exists, err := model.Query[models.StudyGroup]().WhereEq("course_id", course.ID).Exists(ctx)
	if err != nil || exists {
		return err
	}

	for _, g := range demoGroups {
		code, err := joinCode(ctx, 6)
		if err != nil {
			return err
		}
		group := models.StudyGroup{CourseID: course.ID, Name: g.Name, Color: g.Color, InviteCode: code}
		if err := model.Create(ctx, &group); err != nil {
			return err
		}

		if _, err := db.Exec(ctx,
			`update enrollments set study_group_id = ?
			 where course_id = ? and role = ? and user_id in (select id from users where email in (?))`,
			group.ID, course.ID, models.EnrollmentStudent, db.In(g.Students)); err != nil {
			return err
		}
	}

	return nil
}

// seedDemoProblems додає лише ті демо-задачі, яких у банку ще немає за назвою.
func seedDemoProblems(ctx context.Context, teacher models.User) error {
	existing, err := db.Table("problems").WhereEq("owner_id", teacher.ID).WhereNotNull("title").Pluck[string](ctx, "title")
	if err != nil {
		return err
	}

	for _, p := range demoProblems {
		if slices.Contains(existing, p.Title) {
			continue
		}
		spec, err := json.Marshal(p.Spec)
		if err != nil {
			return err
		}
		if err := model.Create(ctx, &models.Problem{
			OwnerID:       teacher.ID,
			Title:         new(p.Title),
			Subject:       models.SubjectAlgebra,
			Statement:     p.Statement,
			AnswerType:    p.Type,
			AnswerSpec:    db.NewJSON(json.RawMessage(spec)),
			DefaultPoints: p.Points,
			Tags:          db.NewJSON([]string{"демо"}),
		}); err != nil {
			return err
		}
	}

	return nil
}

// Демо-завдання на весь курс — видані, тож кожен демо-учень одразу має що розвʼязати.
var demoAssignments = []struct {
	Title            string
	Problems         []string
	DueInDays        int
	AllowLate        bool
	ShowAnswersAfter models.ShowAnswersAfter
}{
	{"Демо: дроби й корені", []string{"Сума дробів", "Периметр прямокутника", "Корені рівняння"}, 7, false, models.ShowAnswersAfterGrade},
	{"Демо: система рівнянь", []string{"Система рівнянь"}, 3, true, models.ShowAnswersAfterDue},
}

// seedDemoAssignments створює й публікує демо-завдання тими самими діями, що й
// редактор. Пропускає завдання, яке вже є в курсі, і те, для якого в банку викладача
// немає якоїсь активної задачі (її могли перейменувати чи заархівувати).
func seedDemoAssignments(ctx context.Context, course models.Course, teacher models.User) error {
	viewer, err := policies.LoadCourseViewer(ctx, course.ID, teacher.ID)
	if err != nil {
		return err
	}
	var topicID *int64
	topic, err := model.Query[models.Topic]().WhereEq("course_id", course.ID).OrderBy("position").OrderBy("id").First(ctx)
	if err == nil {
		topicID = &topic.ID
	} else if !db.IsNotFound(err) {
		return err
	}

	for _, a := range demoAssignments {
		exists, err := model.Query[models.Assignment]().WhereEq("course_id", course.ID).WhereEq("title", a.Title).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		items := []assignments.Item{}
		for _, title := range a.Problems {
			problem, err := model.Query[models.Problem]().
				WhereEq("owner_id", teacher.ID).
				WhereEq("title", title).
				WhereNull("archived_at").
				First(ctx)
			if db.IsNotFound(err) {
				break
			}
			if err != nil {
				return err
			}
			items = append(items, assignments.Item{ProblemID: problem.ID, Points: problem.DefaultPoints})
		}
		if len(items) != len(a.Problems) {
			continue
		}

		now := date.Now(ctx).UTC()
		due := time.Date(now.Year(), now.Month(), now.Day()+a.DueInDays, 18, 0, 0, 0, time.UTC)
		assignment, err := assignments.Create(ctx, &course, viewer, assignments.Fields{
			Title:            a.Title,
			Instructions:     new("Демонстраційне завдання для ручної перевірки."),
			TopicID:          topicID,
			Kind:             models.AssignmentHomework,
			DueAt:            &due,
			AllowLate:        a.AllowLate,
			AttemptsLimit:    2,
			ShowAnswersAfter: a.ShowAnswersAfter,
			Items:            items,
			Targets:          assignments.Targets{Course: true, GroupIDs: []int64{}, StudentIDs: []int64{}},
		})
		if err != nil {
			return err
		}
		if err := assignments.Publish(ctx, &assignment, viewer); err != nil {
			return err
		}
	}

	return nil
}

// joinCode — вільний код вступу без схожих символів (0/O, 1/I/L), як
// GenerateJoinCodeService у PHP: до 10 спроб, код не має збігатися ні з кодом
// групи, ні з запрошенням. Перенесеться в дію G3, коли зʼявиться створення груп.
func joinCode(ctx context.Context, length int) (string, error) {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

	for range 10 {
		code := make([]byte, length)
		for i := range code {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
			if err != nil {
				return "", err
			}
			code[i] = alphabet[n.Int64()]
		}

		taken, err := db.Table("study_groups").WhereEq("invite_code", string(code)).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			taken, err = db.Table("course_invites").WhereEq("code", string(code)).Exists(ctx)
			if err != nil {
				return "", err
			}
		}
		if !taken {
			return string(code), nil
		}
	}

	return "", fmt.Errorf("could not generate a unique join code")
}
