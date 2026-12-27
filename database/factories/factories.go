package factories

import (
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// Фабрики для тестів. Кожна сама створює батьків, яких потребує (For), тож
// `client.Create(factories.Submission)` дає повний ланцюжок курс → завдання → учень.

var SocialAccount = factory.New(func(fake *factory.Faker) models.SocialAccount {
	return models.SocialAccount{
		Provider:   "google",
		ProviderID: fake.Unique().Alphanumeric(21),
		Email:      new(fake.Email()),
	}
}).For(User)

var TeacherApplication = factory.New(func(fake *factory.Faker) models.TeacherApplication {
	return models.TeacherApplication{
		Subjects:   db.NewJSON([]models.Subject{models.SubjectAlgebra}),
		Experience: fake.Paragraph(),
		Education:  new("Педагогічний університет, математика"),
		Status:     models.ApplicationPending,
	}
}).For(User, "user")

var GradingScale = factory.New(func(fake *factory.Faker) models.GradingScale {
	return models.GradingScale{
		Name: "Моя шкала",
		Thresholds: db.NewJSON([]models.GradeThreshold{
			{Grade: 12, Min: 95}, {Grade: 9, Min: 75}, {Grade: 6, Min: 50}, {Grade: 3, Min: 25}, {Grade: 1, Min: 0},
		}),
	}
})

var Course = factory.New(func(fake *factory.Faker) models.Course {
	return models.Course{
		Title:      strings.TrimSuffix(fake.Sentence(), "."),
		Subject:    models.Subject(fake.Pick(string(models.SubjectMath), string(models.SubjectAlgebra), string(models.SubjectGeometry))),
		Status:     models.CourseActive,
		GradeLevel: new(int16(fake.Number(5, 11))),
	}
}).For(User, "teacher")

var StudyGroup = factory.New(func(fake *factory.Faker) models.StudyGroup {
	return models.StudyGroup{
		Name:       fake.Unique().Alphanumeric(6),
		Color:      models.GroupColor(fake.Pick("blue", "green", "amber", "red", "purple", "teal", "pink", "slate")),
		InviteCode: strings.ToUpper(fake.Unique().Alphanumeric(6)),
	}
}).For(Course)

var Enrollment = factory.New(func(fake *factory.Faker) models.Enrollment {
	return models.Enrollment{
		Role:     models.EnrollmentStudent,
		JoinedAt: fake.Past(30 * 24 * time.Hour),
	}
}).For(Course).For(User)

var Topic = factory.New(func(fake *factory.Faker) models.Topic {
	return models.Topic{
		Title:    strings.TrimSuffix(fake.Sentence(), "."),
		Position: int32(fake.Number(1, 1000)),
	}
}).For(Course)

var CourseInvite = factory.New(func(fake *factory.Faker) models.CourseInvite {
	return models.CourseInvite{
		Code:      strings.ToUpper(fake.Unique().Alphanumeric(8)),
		ExpiresAt: fake.Future(7 * 24 * time.Hour),
	}
}).For(Course)

var StudentNote = factory.New(func(fake *factory.Faker) models.StudentNote {
	return models.StudentNote{Body: fake.Sentence()}
}).For(Enrollment)

var Problem = factory.New(func(fake *factory.Faker) models.Problem {
	spec, _ := json.Marshal(map[string]any{"value": "42", "tolerance": 0})

	return models.Problem{
		Title:         new(strings.TrimSuffix(fake.Sentence(), ".")),
		Subject:       models.SubjectAlgebra,
		Statement:     "Обчисліть $6 \\cdot 7$.",
		AnswerType:    models.AnswerNumber,
		AnswerSpec:    db.NewJSON(json.RawMessage(spec)),
		DefaultPoints: 1,
		Tags:          db.NewJSON([]string{}),
	}
}).For(User, "owner")

var Assignment = factory.New(func(fake *factory.Faker) models.Assignment {
	return models.Assignment{
		Title:            strings.TrimSuffix(fake.Sentence(), "."),
		Kind:             models.AssignmentHomework,
		Status:           models.AssignmentDraft,
		AttemptsLimit:    1,
		ShowAnswersAfter: models.ShowAnswersAfterGrade,
	}
}).For(Course)

// Published — видане завдання з дедлайном через тиждень.
func Published(fake *factory.Faker, a *models.Assignment) {
	a.Status = models.AssignmentPublished
	a.PublishedAt = new(fake.Past(time.Hour))
	a.DueAt = new(fake.Future(7 * 24 * time.Hour))
}

var AssignmentProblem = factory.New(func(fake *factory.Faker) models.AssignmentProblem {
	return models.AssignmentProblem{Position: int16(fake.Number(1, 100)), Points: 1}
}).For(Assignment).For(Problem)

var AssignmentTarget = factory.New(func(fake *factory.Faker) models.AssignmentTarget {
	return models.AssignmentTarget{TargetType: models.TargetStudent, TargetID: int64(fake.Number(1, 1_000_000))}
}).For(Assignment)

var Submission = factory.New(func(fake *factory.Faker) models.Submission {
	return models.Submission{Status: models.SubmissionAssigned, Attempt: 1}
}).For(Assignment).For(User, "student")

var Answer = factory.New(func(fake *factory.Faker) models.Answer {
	value := db.NewJSON(json.RawMessage(`"42"`))

	return models.Answer{Value: &value}
}).For(Submission).For(Problem)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Sentence(), CreatedAt: new(fake.Past(time.Hour))}
}).For(Submission)

var Attachment = factory.New(func(fake *factory.Faker) models.Attachment {
	name := fake.Unique().Alphanumeric(16)

	return models.Attachment{
		Collection:   models.CollectionFigures,
		Disk:         "media",
		Path:         "problems/" + name + ".png",
		OriginalName: name + ".png",
		MimeType:     "image/png",
		Size:         int64(fake.Number(1_000, 500_000)),
	}
}).For(Problem, "attachable")

var ParentLink = factory.New(func(fake *factory.Faker) models.ParentLink {
	return models.ParentLink{ConfirmedAt: new(fake.Past(24 * time.Hour))}
}).For(User, "parent").For(User, "student")

var LessonRequest = factory.New(func(fake *factory.Faker) models.LessonRequest {
	return models.LessonRequest{
		Name:    fake.Name(),
		Contact: fake.PhoneNumber(),
		Status:  models.LessonRequestNew,
	}
})
