package commands

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/access"
	"app/actions/openreviews"
	"app/models"
)

// OpenReviewsRace — перевірка гонок спільної черги відкритих курсів (G17) на справжніх
// паралельних транзакціях: тести йдуть в одній транзакції й цього не бачать.
// Створює власні пробні записи й прибирає їх за собою.
//
// Запуск вручну: laravel prototype:claim-race
type OpenReviewsRace struct{}

func (*OpenReviewsRace) Name() string { return "prototype:claim-race" }
func (*OpenReviewsRace) Description() string {
	return "Перевірити гонки черги відкритих курсів: одну роботу бере один, не більше 3 одночасно"
}

func (*OpenReviewsRace) Run(ctx context.Context, c *console.Console) error {
	stamp := time.Now().UnixNano()
	probe := func(name string, reviewer bool) (models.User, error) {
		now := time.Now()
		user := models.User{
			Name: "claim-probe " + name, Email: fmt.Sprintf("claim-probe-%s-%d@example.test", name, stamp),
			Password: new("-"), IsActive: true, EmailVerifiedAt: &now, ReviewsOpenCourses: reviewer,
		}
		if err := model.Create(ctx, &user); err != nil {
			return user, err
		}
		if !reviewer {
			return user, nil
		}

		return user, access.Assign(ctx, user.ID, access.Teacher)
	}

	var created []models.User
	defer func() {
		for i := range created {
			_ = model.Delete(ctx, &created[i])
		}
	}()
	users := map[string]models.User{}
	for name, reviewer := range map[string]bool{"teacher": true, "first": true, "second": true, "student": false} {
		user, err := probe(name, reviewer)
		if err != nil {
			return err
		}
		created = append(created, user)
		users[name] = user
	}

	teacher := users["teacher"]
	course := models.Course{
		Title: "claim-probe", Subject: models.SubjectAlgebra, TeacherID: teacher.ID, Status: models.CourseActive, IsOpen: true,
	}
	if err := model.Create(ctx, &course); err != nil {
		return err
	}
	// Курс тягне за собою завдання й здачі (каскад), тож прибираємо лише його.
	defer func() { _ = model.Delete(ctx, &course) }()

	now := time.Now()
	assignment := models.Assignment{
		CourseID: course.ID, Title: "claim-probe", Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: &now, AttemptsLimit: 5, ShowAnswersAfter: models.ShowAnswersAfterGrade, CreatedBy: &teacher.ID,
	}
	if err := model.Create(ctx, &assignment); err != nil {
		return err
	}
	works := make([]models.Submission, 5)
	for i := range works {
		works[i] = models.Submission{
			AssignmentID: assignment.ID, StudentID: users["student"].ID, Status: models.SubmissionSubmitted,
			Attempt: int16(i + 1), SubmittedAt: &now,
		}
		if err := model.Create(ctx, &works[i]); err != nil {
			return err
		}
	}

	// together запускає заявки одночасно й повертає, скільки з них вдалися.
	together := func(claims ...func() error) int {
		var wg sync.WaitGroup
		start := make(chan struct{})
		results := make([]error, len(claims))
		for i, claim := range claims {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				results[i] = claim()
			}()
		}
		close(start)
		wg.Wait()

		won := 0
		for _, err := range results {
			if err == nil {
				won++
			}
		}

		return won
	}
	claim := func(name string, work models.Submission) func() error {
		user := users[name]

		return func() error { return openreviews.Claim(ctx, &user, work.ID) }
	}

	failed := 0
	check := func(name string, got, want int) {
		if got != want {
			failed++
			c.Line(fmt.Sprintf("FAIL  %s: вдалося %d, очікували %d", name, got, want))
			return
		}
		c.Line("ok    " + name)
	}

	for round := 0; round < 20; round++ {
		work := works[0]
		check(fmt.Sprintf("раунд %d: одну роботу одночасно беруть двоє — виграє один", round+1),
			together(claim("first", work), claim("second", work)), 1)
		for _, name := range []string{"first", "second"} {
			user := users[name]
			_ = openreviews.Release(ctx, &user, work.ID)
		}
	}

	check("одна людина одночасно бере чотири роботи — вдається три",
		together(claim("first", works[1]), claim("first", works[2]), claim("first", works[3]), claim("first", works[4])),
		openreviews.MaxClaims)

	if failed > 0 {
		return fmt.Errorf("%d перевірок не пройшли", failed)
	}
	c.Line("Усі перевірки пройдені.")

	return nil
}
