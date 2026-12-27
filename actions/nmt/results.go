package nmt

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/actions/problems"
	"app/models"
)

// reviewTopics — скільки найслабших тем радимо повторити.
const reviewTopics = 3

// Result — завершена спроба: бали, розклад за темами й розбір кожної задачі.
type Result struct {
	ID          int64     `json:"id"`
	Test        TestRef   `json:"test"`
	IsAvailable bool      `json:"is_available"`
	FinishedAt  time.Time `json:"finished_at"`
	Score       float64   `json:"score"`
	MaxScore    float64   `json:"max_score"`
	ScaledScore *int16    `json:"scaled_score"`
	// PassScore — з якого тестового бала починається шкала; nil — шкали немає.
	PassScore *int `json:"pass_score"`
	// Topics — бали за темами по порядку програми; задачі без теми — останніми.
	Topics []TopicScore `json:"topics"`
	// Review — найслабші теми, від найгіршої; порожньо, якщо тема одна: порівнювати нема з чим.
	Review   []ReviewTopic   `json:"review"`
	Problems []ResultProblem `json:"problems"`
}

// TopicScore — скільки балів набрано з теми; ID nil — задачі без теми.
type TopicScore struct {
	ID       *int64  `json:"id"`
	Name     *string `json:"name"`
	Score    float64 `json:"score"`
	MaxScore float64 `json:"max_score"`
}

// ReviewTopic — тема, яку варто повторити; TestID — тематичний тест, якщо він є.
type ReviewTopic struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	TestID *int64 `json:"test_id"`
}

// ResultProblem — задача з відповіддю учня, правильною відповіддю й розвʼязком. Лише для
// завершеної спроби: у відкритій (AttemptProblem) цих полів немає.
type ResultProblem struct {
	ProblemID     int64                `json:"problem_id"`
	Points        int16                `json:"points"`
	Statement     string               `json:"statement"`
	AnswerType    models.AnswerType    `json:"answer_type"`
	Options       *[]json.RawMessage   `json:"options"`
	Rows          *[]json.RawMessage   `json:"rows"`
	Value         json.RawMessage      `json:"value"`
	Result        *models.AnswerResult `json:"result"`
	Earned        float64              `json:"earned"`
	TopicName     *string              `json:"topic_name"`
	CorrectAnswer json.RawMessage      `json:"correct_answer"`
	Solution      *string              `json:"solution"`
}

type resultItem struct {
	attemptItem

	Result    *models.AnswerResult
	Earned    float64
	Solution  *string
	TopicID   *int64
	TopicName *string
}

// ShowResult — сторінка завершеної спроби.
func ShowResult(ctx context.Context, attempt *models.NmtAttempt, test *models.NmtTest) (Result, Figures, error) {
	result := Result{
		ID: attempt.ID, Test: refOf(test), IsAvailable: test.IsPublished, FinishedAt: *attempt.FinishedAt, ScaledScore: attempt.ScaledScore,
		Problems: []ResultProblem{},
	}
	if attempt.Score != nil && attempt.MaxScore != nil {
		result.Score, result.MaxScore = attempt.Score.Float64(), attempt.MaxScore.Float64()
	}
	if attempt.Scale != nil && len(attempt.Scale.V) > 0 {
		result.PassScore = &attempt.Scale.V[0].Score
	}

	items, err := db.Select[resultItem](ctx, `select tp.problem_id, tp.points, p.statement, p.answer_type, p.answer_spec, p.solution,
		answer.value, answer.result, coalesce(answer.points, 0)::float8 as earned, topic.id as topic_id, topic.name as topic_name
		from nmt_test_problems tp join problems p on p.id = tp.problem_id
		left join nmt_topics topic on topic.id = p.nmt_topic_id
		left join nmt_attempt_answers answer on answer.problem_id = tp.problem_id and answer.nmt_attempt_id = ?
		where tp.nmt_test_id = ? order by tp.position`, attempt.ID, attempt.NmtTestID)
	if err != nil {
		return result, nil, err
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ProblemID
		problem := ResultProblem{
			ProblemID: item.ProblemID, Points: item.Points, Statement: item.Statement, AnswerType: item.AnswerType, Value: item.value(),
			Result: item.Result, Earned: item.Earned, TopicName: item.TopicName, CorrectAnswer: item.AnswerSpec.V, Solution: item.Solution,
		}
		problem.Options, problem.Rows = problems.PublicSpec(item.AnswerType, item.AnswerSpec.V)
		result.Problems = append(result.Problems, problem)
	}

	if result.Topics, err = topicScores(ctx, attempt); err != nil {
		return result, nil, err
	}
	if result.Review, err = weakest(ctx, result.Topics, test.ID); err != nil {
		return result, nil, err
	}
	figures, err := figuresOf(ctx, ids)

	return result, figures, err
}

func topicScores(ctx context.Context, attempt *models.NmtAttempt) ([]TopicScore, error) {
	topics, err := db.Select[TopicScore](ctx, `select topic.id, topic.name,
		coalesce(sum(answer.points), 0)::float8 as score, sum(tp.points)::float8 as max_score
		from nmt_test_problems tp join problems p on p.id = tp.problem_id
		left join nmt_topics topic on topic.id = p.nmt_topic_id
		left join nmt_attempt_answers answer on answer.problem_id = tp.problem_id and answer.nmt_attempt_id = ?
		where tp.nmt_test_id = ?
		group by topic.id order by topic.section nulls last, topic.position, topic.id`, attempt.ID, attempt.NmtTestID)
	if topics == nil {
		topics = []TopicScore{}
	}

	return topics, err
}

// weakest обирає теми з найменшою часткою набраних балів і шукає до них тематичний тест —
// найновіший опублікований, але не той, який щойно пройшли.
func weakest(ctx context.Context, topics []TopicScore, testID int64) ([]ReviewTopic, error) {
	review := []ReviewTopic{}
	if len(topics) < 2 {
		return review, nil
	}
	lost := slices.DeleteFunc(slices.Clone(topics), func(t TopicScore) bool { return t.ID == nil || t.Score >= t.MaxScore })
	slices.SortStableFunc(lost, func(a, b TopicScore) int { return cmp.Compare(a.Score/a.MaxScore, b.Score/b.MaxScore) })
	lost = lost[:min(len(lost), reviewTopics)]
	if len(lost) == 0 {
		return review, nil
	}

	ids := make([]int64, len(lost))
	for i, topic := range lost {
		ids[i] = *topic.ID
	}
	type topicTest struct{ TopicID, TestID int64 }
	found, err := db.Select[topicTest](ctx, `select distinct on (nmt_topic_id) nmt_topic_id as topic_id, id as test_id
		from nmt_tests where is_published and kind = ? and id <> ? and nmt_topic_id in (?)
		order by nmt_topic_id, year desc, id desc`, models.NmtByTopic, testID, db.In(ids))
	if err != nil {
		return nil, err
	}
	tests := map[int64]*int64{}
	for _, test := range found {
		tests[test.TopicID] = &test.TestID
	}
	for _, topic := range lost {
		review = append(review, ReviewTopic{ID: *topic.ID, Name: *topic.Name, TestID: tests[*topic.ID]})
	}

	return review, nil
}
