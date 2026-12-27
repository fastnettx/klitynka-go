package models

// Переліки з app/Enums PHP-версії: іменовані рядки, які пишуться в базу як є.
// Ролі й права — у пакеті access. TaskPriority не переносимо: він лишився від
// видалених карток-завдань і ніде не вживається.

// Subject — предмет курсу чи задачі.
type Subject string

const (
	SubjectMath     Subject = "math"
	SubjectAlgebra  Subject = "algebra"
	SubjectGeometry Subject = "geometry"
)

// Label — назва предмета для інтерфейсу й листів.
func (s Subject) Label() string {
	switch s {
	case SubjectAlgebra:
		return "Алгебра"
	case SubjectGeometry:
		return "Геометрія"
	default:
		return "Математика"
	}
}

type CourseStatus string

const (
	CourseActive   CourseStatus = "active"
	CourseArchived CourseStatus = "archived"
)

// EnrollmentRole — роль людини в конкретному курсі. Глобальна роль (access)
// каже, ким людина є на платформі; ця — що вона може в цьому курсі.
type EnrollmentRole string

const (
	EnrollmentTeacher   EnrollmentRole = "teacher"
	EnrollmentAssistant EnrollmentRole = "assistant"
	EnrollmentStudent   EnrollmentRole = "student"
)

// GroupColor — назва з палітри, а не довільний hex: фронтенд дає кожній назві
// колір у світлій і темній темах.
type GroupColor string

const (
	GroupBlue   GroupColor = "blue"
	GroupGreen  GroupColor = "green"
	GroupAmber  GroupColor = "amber"
	GroupRed    GroupColor = "red"
	GroupPurple GroupColor = "purple"
	GroupTeal   GroupColor = "teal"
	GroupPink   GroupColor = "pink"
	GroupSlate  GroupColor = "slate"
)

// Subjects — предмети по порядку, як `Subject::cases()`.
var Subjects = []Subject{SubjectMath, SubjectAlgebra, SubjectGeometry}

// AnswerTypes — типи відповіді по порядку, як `AnswerType::cases()`.
var AnswerTypes = []AnswerType{AnswerNumber, AnswerExpression, AnswerChoice, AnswerMultiChoice, AnswerMatching, AnswerText, AnswerFile}

// GroupColors — палітра по порядку, як `GroupColor::cases()`.
var GroupColors = []GroupColor{GroupBlue, GroupGreen, GroupAmber, GroupRed, GroupPurple, GroupTeal, GroupPink, GroupSlate}

// AnswerType — як учень відповідає на задачу; від нього залежить формат answer_spec.
type AnswerType string

const (
	AnswerNumber      AnswerType = "number"
	AnswerExpression  AnswerType = "expression"
	AnswerChoice      AnswerType = "choice"
	AnswerMultiChoice AnswerType = "multi_choice"
	// AnswerMatching — відповідність (G14): кожному рядку — один варіант, бали за рядок.
	AnswerMatching AnswerType = "matching"
	AnswerText     AnswerType = "text"
	AnswerFile     AnswerType = "file"
)

// IsAutoChecked — текст і файл завжди перевіряє людина.
func (t AnswerType) IsAutoChecked() bool {
	return t != AnswerText && t != AnswerFile
}

// AnswerResult — що вирішила автоперевірка.
type AnswerResult string

const (
	AnswerCorrect   AnswerResult = "correct"
	AnswerIncorrect AnswerResult = "incorrect"
	// AnswerPartial — лише відповідність: вірна частина рядків.
	AnswerPartial     AnswerResult = "partial"
	AnswerNeedsReview AnswerResult = "needs_review"
)

// AssignmentKind — домашнє, контрольна чи робота на уроці.
type AssignmentKind string

const (
	AssignmentHomework  AssignmentKind = "homework"
	AssignmentTest      AssignmentKind = "test"
	AssignmentClasswork AssignmentKind = "classwork"
)

// AssignmentStatus — чернетку бачить лише персонал курсу; публікація видає
// завдання учням; закрите більше не приймає здач.
type AssignmentStatus string

const (
	AssignmentDraft     AssignmentStatus = "draft"
	AssignmentPublished AssignmentStatus = "published"
	AssignmentClosed    AssignmentStatus = "closed"
)

// AssignmentTargetType — кому видано завдання.
type AssignmentTargetType string

const (
	TargetCourse  AssignmentTargetType = "course"
	TargetGroup   AssignmentTargetType = "group"
	TargetStudent AssignmentTargetType = "student"
)

// ShowAnswersAfter — коли учень бачить правильні відповіді.
type ShowAnswersAfter string

const (
	ShowAnswersNever      ShowAnswersAfter = "never"
	ShowAnswersAfterDue   ShowAnswersAfter = "after_due"
	ShowAnswersAfterGrade ShowAnswersAfter = "after_grade"
)

// SubmissionStatus — стан здачі. «Пропущено» не зберігається: його обчислюють
// із дедлайну.
type SubmissionStatus string

const (
	SubmissionAssigned   SubmissionStatus = "assigned"
	SubmissionInProgress SubmissionStatus = "in_progress"
	SubmissionSubmitted  SubmissionStatus = "submitted"
	SubmissionGraded     SubmissionStatus = "graded"
	SubmissionReturned   SubmissionStatus = "returned"
)

type TeacherApplicationStatus string

const (
	ApplicationPending   TeacherApplicationStatus = "pending"
	ApplicationApproved  TeacherApplicationStatus = "approved"
	ApplicationRejected  TeacherApplicationStatus = "rejected"
	ApplicationCancelled TeacherApplicationStatus = "cancelled"
)

type LessonRequestStatus string

const (
	LessonRequestNew       LessonRequestStatus = "new"
	LessonRequestContacted LessonRequestStatus = "contacted"
	LessonRequestClosed    LessonRequestStatus = "closed"
)

// NotificationEvent — подія, про яку сповіщаємо. У дзвіночок приходить кожна,
// крім щотижневого листа батькам; лист — якщо користувач його не вимкнув.
type NotificationEvent string

const (
	EventAssignmentIssued   NotificationEvent = "assignment_issued"
	EventDeadlineSoon       NotificationEvent = "deadline_soon"
	EventSubmissionReturned NotificationEvent = "submission_returned"
	EventSubmissionGraded   NotificationEvent = "submission_graded"
	EventCommentAdded       NotificationEvent = "comment_added"
	EventParentLinked       NotificationEvent = "parent_linked"
	EventWeeklyDigest       NotificationEvent = "weekly_digest"
	// EventBonusLessonEarned — викладачам курсів учня й адміністраторам: учень набрав
	// зірок на безкоштовне заняття (G10).
	EventBonusLessonEarned NotificationEvent = "bonus_lesson_earned"
	// EventMessageReceived — лист про непрочитане повідомлення в розмові (G16). У дзвіночок не йде:
	// у розмов власний лічильник у меню.
	EventMessageReceived NotificationEvent = "message_received"
)

// PuzzleStatus — чернетку бачить лише адмінка, опубліковану — учні, архівна зникає зі
// списку, але зароблені за неї зірки лишаються.
type PuzzleStatus string

const (
	PuzzleDraft     PuzzleStatus = "draft"
	PuzzlePublished PuzzleStatus = "published"
	PuzzleArchived  PuzzleStatus = "archived"
)

// PuzzleStatuses — статуси по порядку.
var PuzzleStatuses = []PuzzleStatus{PuzzleDraft, PuzzlePublished, PuzzleArchived}

// Label — назва статусу головоломки для адмінки.
func (s PuzzleStatus) Label() string {
	switch s {
	case PuzzlePublished:
		return "Опубліковано"
	case PuzzleArchived:
		return "В архіві"
	default:
		return "Чернетка"
	}
}

// PuzzleAnswerTypes — головоломку перевіряє лише система, тому тексту й фото немає.
var PuzzleAnswerTypes = []AnswerType{AnswerNumber, AnswerExpression, AnswerChoice, AnswerMultiChoice}

// NmtAnswerTypes — завдання НМТ теж перевіряє лише система; є й відповідність.
var NmtAnswerTypes = []AnswerType{AnswerNumber, AnswerExpression, AnswerChoice, AnswerMultiChoice, AnswerMatching}

// GoogleAuthError — код невдалого входу через Google; фронтенд перекладає його.
type GoogleAuthError string

const (
	GoogleNotConfigured   GoogleAuthError = "google_not_configured"
	GoogleDenied          GoogleAuthError = "google_denied"
	GoogleState           GoogleAuthError = "google_state"
	GoogleFailed          GoogleAuthError = "google_failed"
	GoogleEmailUnverified GoogleAuthError = "google_email_unverified"
	GoogleTaken           GoogleAuthError = "google_taken"
	GoogleAlreadyLinked   GoogleAuthError = "google_already_linked"
	AccountInactive       GoogleAuthError = "account_inactive"
)

// Label — назва статусу заявки викладача (TeacherApplicationStatus::label).
func (s TeacherApplicationStatus) Label() string {
	switch s {
	case ApplicationPending:
		return "На розгляді"
	case ApplicationApproved:
		return "Підтверджено"
	case ApplicationRejected:
		return "Відхилено"
	case ApplicationCancelled:
		return "Скасовано"
	default:
		return string(s)
	}
}

// TeacherApplicationStatuses — статуси заявки по порядку, як `cases()`.
var TeacherApplicationStatuses = []TeacherApplicationStatus{
	ApplicationPending, ApplicationApproved, ApplicationRejected, ApplicationCancelled,
}

// Label — назва статусу заявки на заняття (LessonRequestStatus::label).
func (s LessonRequestStatus) Label() string {
	switch s {
	case LessonRequestNew:
		return "Нова"
	case LessonRequestContacted:
		return "Звʼязалися"
	case LessonRequestClosed:
		return "Закрита"
	default:
		return string(s)
	}
}

// Color — колір бейджа в адмінці (LessonRequestStatus::color).
func (s LessonRequestStatus) Color() string {
	switch s {
	case LessonRequestNew:
		return "warning"
	case LessonRequestContacted:
		return "info"
	default:
		return "gray"
	}
}

// LessonRequestStatuses — статуси заявки на заняття по порядку, як `cases()`.
var LessonRequestStatuses = []LessonRequestStatus{LessonRequestNew, LessonRequestContacted, LessonRequestClosed}
