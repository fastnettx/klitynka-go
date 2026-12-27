package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/nmt"
	"app/models"
)

// NmtFinishRace — перевірка гонок тесту НМТ (G14) на справжніх паралельних транзакціях:
// тести йдуть в одній транзакції й цього не бачать. Створює власні пробні записи й
// прибирає їх за собою.
//
// Запуск вручну: laravel prototype:nmt-finish
type NmtFinishRace struct{}

func (*NmtFinishRace) Name() string { return "prototype:nmt-finish" }
func (*NmtFinishRace) Description() string {
	return "Перевірити гонки тесту НМТ: два «Завершити» дають один результат, два «Почати» — одну спробу"
}

func (*NmtFinishRace) Run(ctx context.Context, c *console.Console) (err error) {
	stamp := time.Now().UnixNano()
	owner := models.User{
		Name: "nmt-probe", Email: fmt.Sprintf("nmt-probe-%d@example.test", stamp), Password: new("-"), IsActive: true,
	}
	if err := model.Create(ctx, &owner); err != nil {
		return err
	}
	var exam models.NmtTest
	var problem models.Problem
	// Спроби тримають тест, а тест — задачу: прибираємо в цьому порядку.
	defer func() {
		for _, step := range []struct {
			query string
			id    int64
		}{
			{"delete from nmt_attempts where nmt_test_id = ?", exam.ID},
			{"delete from nmt_tests where id = ?", exam.ID},
			{"delete from problems where id = ?", problem.ID},
			{"delete from users where id = ?", owner.ID},
		} {
			if _, failure := db.Exec(ctx, step.query, step.id); failure != nil && err == nil {
				err = fmt.Errorf("прибирання пробних записів: %w", failure)
			}
		}
	}()

	problem = models.Problem{
		OwnerID: owner.ID, Subject: models.SubjectAlgebra, Statement: "nmt-probe", AnswerType: models.AnswerNumber,
		AnswerSpec: db.JSON[json.RawMessage]{V: json.RawMessage(`{"value":"42","tolerance":0}`)}, DefaultPoints: 2,
	}
	if err := model.Create(ctx, &problem); err != nil {
		return err
	}
	// Почати можна лише опублікований тест, тож пробний видно в розділі, доки йде перевірка.
	exam = models.NmtTest{
		Title: "nmt-probe", Year: nmt.MinYear, Kind: models.NmtFull, DurationMinutes: 60, IsPublished: true, CreatedBy: &owner.ID,
	}
	if err := model.Create(ctx, &exam); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "insert into nmt_test_problems (nmt_test_id, problem_id, position, points) values (?, ?, 1, 2)",
		exam.ID, problem.ID); err != nil {
		return err
	}

	// together запускає дії одночасно й повертає їхні помилки.
	together := func(actions ...func() error) []error {
		var wg sync.WaitGroup
		start := make(chan struct{})
		results := make([]error, len(actions))
		for i, action := range actions {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				results[i] = action()
			}()
		}
		close(start)
		wg.Wait()

		return results
	}

	failed := 0
	check := func(name string, ok bool, got ...any) {
		if !ok {
			failed++
			c.Line(fmt.Sprintf("FAIL  %s: %v", name, got))
			return
		}
		c.Line("ok    " + name)
	}

	for round := 1; round <= 20; round++ {
		who := nmt.Owner{GuestKey: fmt.Sprintf("nmt-probe-%d-%d", stamp, round)}

		var opened [2]models.NmtAttempt
		begin := func(i int) func() error {
			return func() (err error) {
				opened[i], err = nmt.Start(ctx, who, exam.ID, true)
				return err
			}
		}
		errs := together(begin(0), begin(1))
		check(fmt.Sprintf("раунд %d: два «Почати» — одна спроба", round),
			errs[0] == nil && errs[1] == nil && opened[0].ID == opened[1].ID, errs, opened[0].ID, opened[1].ID)
		if errs[0] != nil {
			continue
		}
		id := opened[0].ID
		if err := nmt.Answer(ctx, id, problem.ID, json.RawMessage(`"42"`)); err != nil {
			return err
		}

		// Разом із двома «Завершити» приходить запізніла відповідь: її або враховано, або
		// відхилено, але результат один і збігається з тим, що лежить у відповідях.
		var closed [2]models.NmtAttempt
		finish := func(i int) func() error {
			return func() (err error) {
				closed[i], err = nmt.Finish(ctx, id)
				return err
			}
		}
		late := func() error {
			_ = nmt.Answer(ctx, id, problem.ID, json.RawMessage(`"7"`))
			return nil
		}
		errs = together(finish(0), finish(1), late)
		stored, err := model.Find[models.NmtAttempt](ctx, id)
		if err != nil {
			return err
		}
		consistent, err := db.Select[bool](ctx, `select (value::text = '"42"') = (points = 2) and points = ? from nmt_attempt_answers
			where nmt_attempt_id = ?`, stored.Score, id)
		if err != nil {
			return err
		}
		same := errs[0] == nil && errs[1] == nil && stored.FinishedAt != nil && closed[0].FinishedAt != nil && closed[1].FinishedAt != nil &&
			closed[0].Score.Cmp(*closed[1].Score) == 0 && closed[0].Score.Cmp(*stored.Score) == 0 &&
			closed[0].FinishedAt.Sub(*closed[1].FinishedAt).Abs() < time.Millisecond
		check(fmt.Sprintf("раунд %d: два «Завершити» — один результат", round),
			same && len(consistent) == 1 && consistent[0], errs, closed[0].Score, closed[1].Score, stored.Score, consistent)
	}

	if failed > 0 {
		return fmt.Errorf("%d перевірок не пройшли", failed)
	}
	c.Line("Усі перевірки пройдені.")

	return nil
}
