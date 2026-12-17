package feature_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/models"
	"app/tests"
)

// Сценарії — з TopicApiTest PHP-версії. Окремого списку тем немає: теми — prop
// topics сторінки курсу.

type topicRow struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Position int32  `json:"position"`
}

// topicsOf — теми курсу, як їх показує сторінка курсу.
func topicsOf(t *testing.T, client *laraveltest.Client, viewer models.User, course models.Course) []topicRow {
	t.Helper()

	return as(client, viewer).Get(coursePath(course)).AssertOK().Prop[[]topicRow]("topics")
}

func titlesInOrder(t *testing.T, client *laraveltest.Client, teacher models.User, course models.Course) []string {
	t.Helper()
	titles := []string{}
	for _, topic := range topicsOf(t, client, teacher, course) {
		titles = append(titles, topic.Title)
	}

	return titles
}

// createTopic додає тему через форму й повертає її.
func createTopic(t *testing.T, client *laraveltest.Client, user models.User, course models.Course, title string) models.Topic {
	t.Helper()
	post(as(client, user), coursePath(course, "/topics"), values{"title": title}).AssertValid()

	topic, err := model.Query[models.Topic]().WhereEq("course_id", course.ID).WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return topic
}

func topicPath(topic models.Topic) string {
	return fmt.Sprintf("/topics/%d", topic.ID)
}

func TestNewCourseHasNoTopics(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	as(client, teacher).Get(coursePath(course)).AssertOK().AssertProp("topics", []any{})
}

func TestNewTopicsGoToTheEnd(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	createTopic(t, client, teacher, course, "Лінійні рівняння")
	createTopic(t, client, teacher, course, "Системи рівнянь")

	post(as(client, teacher).From(coursePath(course)), coursePath(course, "/topics"), values{
		"title":       "Квадратні корені",
		"description": "Арифметичний корінь і його властивості.",
	}).
		AssertValid().
		AssertFlash("toast", "Тему додано").
		AssertProp("topics.2.position", 3).
		AssertProp("topics.2.course_id", course.ID).
		AssertProp("topics.2.description", "Арифметичний корінь і його властивості.").
		AssertProp("course.topics_count", 3)

	if got := titlesInOrder(t, client, teacher, course); !slices.Equal(got, []string{"Лінійні рівняння", "Системи рівнянь", "Квадратні корені"}) {
		t.Fatalf("topics = %v", got)
	}
}

func TestTopicTitleIsRequired(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	post(as(client, teacher), coursePath(course, "/topics"), values{"title": ""}).AssertInvalid("title")
	client.AssertDatabaseCount("topics", 0)
}

func TestTopicCanBeRenamed(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	topic := createTopic(t, client, teacher, course, "Лінійні рівняння")

	put(as(client, teacher).From(coursePath(course)), topicPath(topic), values{"title": "Рівняння з однією змінною"}).
		AssertValid().
		AssertFlash("toast", "Тему перейменовано").
		AssertProp("topics.0.title", "Рівняння з однією змінною").
		AssertProp("topics.0.position", 1)
}

func TestTopicsCanBeReordered(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := createTopic(t, client, teacher, course, "A")
	b := createTopic(t, client, teacher, course, "B")
	c := createTopic(t, client, teacher, course, "C")

	put(as(client, teacher).From(coursePath(course)), coursePath(course, "/topic-order"), values{"topic_ids": []int64{c.ID, a.ID, b.ID}}).
		AssertValid().
		AssertProp("topics.0.id", c.ID).
		AssertProp("topics.0.position", 1).
		AssertProp("topics.2.id", b.ID)

	if got := titlesInOrder(t, client, teacher, course); !slices.Equal(got, []string{"C", "A", "B"}) {
		t.Fatalf("topics = %v", got)
	}
}

func TestReorderRejectsAnIncompleteListOrAForeignTopic(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := createTopic(t, client, teacher, course, "A")
	b := createTopic(t, client, teacher, course, "B")
	foreign := createTopic(t, client, teacher, courseOf(t, client, teacher, "Геометрія"), "Чужа")
	order := coursePath(course, "/topic-order")
	stale := "The list must contain every topic of this course exactly once."

	put(as(client, teacher), order, values{"topic_ids": []int64{b.ID}}).AssertInvalidMessage("topic_ids", stale)
	put(as(client, teacher), order, values{"topic_ids": []int64{b.ID, a.ID, foreign.ID}}).AssertInvalidMessage("topic_ids", stale)

	if got := titlesInOrder(t, client, teacher, course); !slices.Equal(got, []string{"A", "B"}) {
		t.Fatalf("topics = %v", got)
	}
}

func TestDeletingATopicClosesThePositionGap(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	createTopic(t, client, teacher, course, "A")
	b := createTopic(t, client, teacher, course, "B")
	createTopic(t, client, teacher, course, "C")

	as(client, teacher).From(coursePath(course)).Delete(topicPath(b)).
		AssertValid().
		AssertFlash("toast", "Тему видалено")

	topics := topicsOf(t, client, teacher, course)
	if len(topics) != 2 || topics[0].Title != "A" || topics[1].Title != "C" || topics[0].Position != 1 || topics[1].Position != 2 {
		t.Fatalf("topics = %+v, want A at 1 and C at 2", topics)
	}
}

func TestTheLastTopicCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	topic := createTopic(t, client, teacher, course, "Єдина")

	as(client, teacher).Delete(topicPath(topic)).AssertValid()

	if got := titlesInOrder(t, client, teacher, course); len(got) != 0 {
		t.Fatalf("topics = %v", got)
	}
}

func TestATopicHoldingAssignmentsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	topic := createTopic(t, client, teacher, course, "A")
	create(t, client, &models.Assignment{
		CourseID: course.ID, TopicID: &topic.ID, Title: "Домашня", Kind: models.AssignmentHomework,
		Status: models.AssignmentDraft, AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
	})

	as(client, teacher).Delete(topicPath(topic)).
		AssertInvalidMessage("topic", "Move the assignments of this topic to another topic before deleting it.")
	client.AssertDatabaseHas("topics", db.Values{"id": topic.ID})
}

func TestAssistantManagesTopics(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	assistant := assistantIn(t, client, course)

	topic := createTopic(t, client, assistant, course, "Від асистента")

	put(as(client, assistant), topicPath(topic), values{"title": "Перейменовано"}).AssertValid()
	client.AssertDatabaseHas("topics", db.Values{"id": topic.ID, "title": "Перейменовано"})

	as(client, assistant).Delete(topicPath(topic)).AssertValid()
	client.AssertDatabaseMissing("topics", db.Values{"id": topic.ID})
}

func TestStudentAndOutsiderCannotModifyTopics(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	topic := createTopic(t, client, teacher, course, "A")
	student := studentIn(t, client, course, nil)
	outsider := userWithRole(t, client, access.Teacher)

	as(client, student).Get(coursePath(course)).
		AssertOK().
		AssertPropCount("topics", 1).
		AssertProp("can.manageTopics", false)

	for _, user := range []models.User{student, outsider} {
		post(as(client, user), coursePath(course, "/topics"), values{"title": "Ні"}).AssertForbidden()
		put(as(client, user), topicPath(topic), values{"title": "Ні"}).AssertForbidden()
		put(as(client, user), coursePath(course, "/topic-order"), values{"topic_ids": []int64{topic.ID}}).AssertForbidden()
		as(client, user).Delete(topicPath(topic)).AssertForbidden()
	}

	client.AssertDatabaseHas("topics", db.Values{"id": topic.ID, "title": "A"})
}
