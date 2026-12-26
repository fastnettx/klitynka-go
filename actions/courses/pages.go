package courses

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/access"
	"app/models"
	"app/policies"
)

// Форми props сторінок курсів замість API Resource у PHP-версії. Пошту людини бачить
// лише персонал курсу (UserContact); учень про викладача знає імʼя й аватар.

type UserSummary struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type UserContact struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar_url"`
}

type GroupSummary struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Color models.GroupColor `json:"color"`
}

type TopicProps struct {
	ID          int64   `json:"id"`
	CourseID    int64   `json:"course_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Position    int32   `json:"position"`
}

// Card — курс, як його бачить конкретна людина. Ключі my_group (лише учню),
// my_group_ids (лише асистенту) і лічильники учнів та груп (усім, крім учня) або є,
// або їх немає зовсім — фронтенд розрізняє ролі за ними, як у PHP-версії.
type Card struct {
	ID          int64               `json:"id"`
	Title       string              `json:"title"`
	Subject     models.Subject      `json:"subject"`
	GradeLevel  *int16              `json:"grade_level"`
	Description *string             `json:"description"`
	Color       *string             `json:"color"`
	Status      models.CourseStatus `json:"status"`
	// IsOpen — відкритий курс (G17): позначка на сторінці курсу.
	IsOpen  bool         `json:"is_open"`
	Teacher *UserSummary `json:"teacher"`
	// MyRole — nil (null) для адміністратора, який у курсі не записаний.
	MyRole *models.EnrollmentRole `json:"my_role"`
	// MyGroup — nil-вказівник: ключа немає; вказівник на nil — індивідуально (null).
	// omitzero, а не omitempty: у json/v2 omitempty прибрав би й null, і порожній список.
	MyGroup       **GroupSummary `json:"my_group,omitzero"`
	MyGroupIDs    *[]int64       `json:"my_group_ids,omitzero"`
	StudentsCount *int           `json:"students_count,omitzero"`
	GroupsCount   *int           `json:"groups_count,omitzero"`
	TopicsCount   int            `json:"topics_count"`
}

func summary(user *models.User) *UserSummary {
	if user == nil {
		return nil
	}

	return &UserSummary{ID: user.ID, Name: user.Name, AvatarURL: user.AvatarURL}
}

func contact(user *models.User) UserContact {
	return UserContact{ID: user.ID, Name: user.Name, Email: user.Email, AvatarURL: user.AvatarURL}
}

func groupSummary(group *models.StudyGroup) *GroupSummary {
	if group == nil {
		return nil
	}

	return &GroupSummary{ID: group.ID, Name: group.Name, Color: group.Color}
}

// withCounts — курс із викладачем і лічильниками: учні, неархівні групи, теми.
func withCounts() *model.Builder[models.Course] {
	return model.Query[models.Course]().
		With("teacher").
		WithCountWhere("enrollments", func(q *model.Builder[models.Enrollment]) *model.Builder[models.Enrollment] {
			return q.WhereEq("role", models.EnrollmentStudent)
		}).
		WithCountWhere("study_groups", func(q *model.Builder[models.StudyGroup]) *model.Builder[models.StudyGroup] {
			return q.WhereEq("is_archived", false)
		}).
		WithCount("topics")
}

// card збирає плитку курсу для глядача з його записом у курсі (або без нього).
func card(course *models.Course, enrollment *models.Enrollment, assistantGroups []int64) Card {
	c := Card{
		ID:          course.ID,
		Title:       course.Title,
		Subject:     course.Subject,
		GradeLevel:  course.GradeLevel,
		Description: course.Description,
		Color:       course.Color,
		Status:      course.Status,
		IsOpen:      course.IsOpen,
		Teacher:     summary(course.Teacher),
		TopicsCount: deref(course.TopicsCount),
	}

	var role models.EnrollmentRole
	if enrollment != nil {
		role = enrollment.Role
		c.MyRole = &role
	}

	switch role {
	case models.EnrollmentStudent:
		group := groupSummary(enrollment.StudyGroup)
		c.MyGroup = &group
	default:
		students, groups := deref(course.EnrollmentsCount), deref(course.StudyGroupsCount)
		c.StudentsCount, c.GroupsCount = &students, &groups
		if role == models.EnrollmentAssistant {
			ids := assistantGroups
			if ids == nil {
				ids = []int64{}
			}
			c.MyGroupIDs = &ids
		}
	}

	return c
}

func deref(n *int) int {
	if n == nil {
		return 0
	}

	return *n
}

// Index — курси користувача по 15, нові зверху. Адміністратор бачить усі.
func Index(ctx context.Context, userID int64, page pagination.Page) (*pagination.Paginator[Card], error) {
	all, err := access.Can(ctx, userID, access.CoursesView)
	if err != nil {
		return nil, err
	}

	query := withCounts()
	if !all {
		query = query.WhereIn("id", model.Query[models.Enrollment]().WhereEq("user_id", userID).Select("course_id"))
	}

	courses, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	enrollments, err := model.Query[models.Enrollment]().
		WhereEq("user_id", userID).
		WhereIn("course_id", model.Keys(courses.Items())).
		With("study_group", "assistant_groups").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	byCourse := make(map[int64]*models.Enrollment, len(enrollments))
	for i := range enrollments {
		byCourse[enrollments[i].CourseID] = &enrollments[i]
	}

	return courses.Map[Card](func(course models.Course) Card {
		enrollment := byCourse[course.ID]
		var groups []int64
		if enrollment != nil {
			for _, g := range enrollment.AssistantGroups {
				groups = append(groups, g.ID)
			}
		}

		return card(&course, enrollment, groups)
	}), nil
}

// ShowCard — шапка курсу для глядача.
func ShowCard(ctx context.Context, courseID int64, viewer *policies.CourseViewer) (Card, error) {
	course, err := withCounts().WhereEq("id", courseID).First(ctx)
	if err != nil {
		return Card{}, err
	}

	if viewer.Enrollment != nil && viewer.Enrollment.StudyGroupID != nil {
		group, err := model.Find[models.StudyGroup](ctx, *viewer.Enrollment.StudyGroupID)
		if err != nil {
			return Card{}, err
		}
		viewer.Enrollment.StudyGroup = &group
	}

	return card(&course, viewer.Enrollment, viewer.AssistantGroupIDs()), nil
}

// Topics — теми курсу по порядку.
func Topics(ctx context.Context, courseID int64) ([]TopicProps, error) {
	topics, err := model.Query[models.Topic]().WhereEq("course_id", courseID).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	props := make([]TopicProps, len(topics))
	for i, t := range topics {
		props[i] = TopicProps{ID: t.ID, CourseID: t.CourseID, Title: t.Title, Description: t.Description, Position: t.Position}
	}

	return props, nil
}

type StudentRow struct {
	ID       int64       `json:"id"`
	User     UserContact `json:"user"`
	JoinedAt time.Time   `json:"joined_at"`
}

type GroupCard struct {
	ID            int64             `json:"id"`
	Name          string            `json:"name"`
	Color         models.GroupColor `json:"color"`
	InviteCode    string            `json:"invite_code"`
	IsArchived    bool              `json:"is_archived"`
	StudentsCount int               `json:"students_count"`
	CanRegenerate bool              `json:"canRegenerate"`
	Students      []StudentRow      `json:"students"`
}

// visibleStudents — учні курсу, яких бачить глядач, за іменем.
func visibleStudents(ctx context.Context, courseID int64, viewer *policies.CourseViewer) *model.Builder[models.Enrollment] {
	query := model.Query[models.Enrollment]().
		Join("users", "users.id", "=", "enrollments.user_id").
		WhereEq("enrollments.course_id", courseID).
		WhereEq("enrollments.role", models.EnrollmentStudent).
		With("user", "study_group").
		OrderBy("users.name").
		OrderBy("enrollments.id")
	if ids := viewer.VisibleGroupIDs(); ids != nil {
		query = query.WhereIn("enrollments.study_group_id", ids)
	}

	return query
}

func studentRows(enrollments []models.Enrollment) []StudentRow {
	rows := make([]StudentRow, 0, len(enrollments))
	for _, e := range enrollments {
		rows = append(rows, StudentRow{ID: e.ID, User: contact(e.User), JoinedAt: e.JoinedAt})
	}

	return rows
}

// Groups — групи курсу з учнями: активні спершу, далі архівні, за назвою.
// Обмежений асистент бачить лише свої (і свої архівні).
func Groups(ctx context.Context, courseID int64, viewer *policies.CourseViewer) ([]GroupCard, error) {
	query := model.Query[models.StudyGroup]().WhereEq("course_id", courseID).OrderBy("is_archived").OrderBy("name")
	if ids := viewer.VisibleGroupIDs(); ids != nil {
		query = query.WhereIn("id", ids)
	}
	groups, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	students, err := visibleStudents(ctx, courseID, viewer).WhereNotNull("enrollments.study_group_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	byGroup := map[int64][]models.Enrollment{}
	for _, s := range students {
		byGroup[*s.StudyGroupID] = append(byGroup[*s.StudyGroupID], s)
	}

	cards := make([]GroupCard, len(groups))
	for i, g := range groups {
		cards[i] = GroupCard{
			ID: g.ID, Name: g.Name, Color: g.Color, InviteCode: g.InviteCode, IsArchived: g.IsArchived,
			StudentsCount: len(byGroup[g.ID]),
			CanRegenerate: viewer.SeesGroup(g.ID),
			Students:      studentRows(byGroup[g.ID]),
		}
	}

	return cards, nil
}

// Individuals — учні без групи (лише для того, хто бачить усіх).
func Individuals(ctx context.Context, courseID int64, viewer *policies.CourseViewer) ([]StudentRow, error) {
	students, err := visibleStudents(ctx, courseID, viewer).WhereNull("enrollments.study_group_id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return studentRows(students), nil
}

type InviteRow struct {
	ID        int64        `json:"id"`
	Code      string       `json:"code"`
	Email     *string      `json:"email"`
	Status    string       `json:"status"`
	ExpiresAt time.Time    `json:"expires_at"`
	UsedAt    *time.Time   `json:"used_at"`
	UsedBy    *UserSummary `json:"used_by"`
	CreatedAt time.Time    `json:"created_at"`
}

// Invites — усі запрошення курсу, нові зверху.
func Invites(ctx context.Context, courseID int64) ([]InviteRow, error) {
	invites, err := model.Query[models.CourseInvite]().
		WhereEq("course_id", courseID).
		With("used_by_user").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]InviteRow, len(invites))
	for i := range invites {
		inv := &invites[i]
		rows[i] = InviteRow{
			ID: inv.ID, Code: inv.Code, Email: inv.Email, Status: InviteStatus(ctx, inv),
			ExpiresAt: inv.ExpiresAt, UsedAt: inv.UsedAt, UsedBy: summary(inv.UsedByUser), CreatedAt: inv.CreatedAt,
		}
	}

	return rows, nil
}

type MemberRow struct {
	ID       int64                 `json:"id"`
	User     UserContact           `json:"user"`
	Role     models.EnrollmentRole `json:"role"`
	GroupIDs *[]int64              `json:"group_ids,omitzero"`
}

type StaffGroup struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	IsArchived bool   `json:"is_archived"`
}

// Members — викладач і асистенти в порядку додавання; учнів тут немає.
func Members(ctx context.Context, courseID int64) ([]MemberRow, []StaffGroup, error) {
	enrollments, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereIn("role", []models.EnrollmentRole{models.EnrollmentTeacher, models.EnrollmentAssistant}).
		With("user", "assistant_groups").
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	rows := make([]MemberRow, len(enrollments))
	for i, e := range enrollments {
		rows[i] = MemberRow{ID: e.ID, User: contact(e.User), Role: e.Role}
		if e.Role == models.EnrollmentAssistant {
			ids := make([]int64, 0, len(e.AssistantGroups))
			for _, g := range e.AssistantGroups {
				ids = append(ids, g.ID)
			}
			rows[i].GroupIDs = &ids
		}
	}

	groups, err := model.Query[models.StudyGroup]().WhereEq("course_id", courseID).OrderBy("is_archived").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	staffGroups := make([]StaffGroup, len(groups))
	for i, g := range groups {
		staffGroups[i] = StaffGroup{ID: g.ID, Name: g.Name, IsArchived: g.IsArchived}
	}

	return rows, staffGroups, nil
}

type StudentCard struct {
	ID       int64         `json:"id"`
	User     UserContact   `json:"user"`
	Group    *GroupSummary `json:"group"`
	JoinedAt time.Time     `json:"joined_at"`
}

// Student — картка учня, якщо глядач його бачить; інакше «не знайдено» (не 403),
// щоб перебором id не дізнатися склад курсу.
func Student(ctx context.Context, courseID, userID int64, viewer *policies.CourseViewer) (StudentCard, error) {
	e, err := visibleStudents(ctx, courseID, viewer).WhereEq("enrollments.user_id", userID).First(ctx)
	if err != nil {
		return StudentCard{}, err
	}

	return StudentCard{ID: e.ID, User: contact(e.User), Group: groupSummary(e.StudyGroup), JoinedAt: e.JoinedAt}, nil
}

// ActiveGroups — куди можна перевести учня.
func ActiveGroups(ctx context.Context, courseID int64) ([]GroupSummary, error) {
	groups, err := model.Query[models.StudyGroup]().
		WhereEq("course_id", courseID).
		WhereEq("is_archived", false).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	summaries := make([]GroupSummary, len(groups))
	for i := range groups {
		summaries[i] = *groupSummary(&groups[i])
	}

	return summaries, nil
}

type NoteRow struct {
	ID        int64        `json:"id"`
	Body      string       `json:"body"`
	Author    *UserSummary `json:"author"`
	CreatedAt time.Time    `json:"created_at"`
	Mine      bool         `json:"mine"`
}

// Notes — нотатки про учня, нові зверху.
func Notes(ctx context.Context, enrollmentID, viewerID int64) ([]NoteRow, error) {
	notes, err := model.Query[models.StudentNote]().
		WhereEq("enrollment_id", enrollmentID).
		With("author").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]NoteRow, len(notes))
	for i, n := range notes {
		rows[i] = NoteRow{
			ID: n.ID, Body: n.Body, Author: summary(n.Author), CreatedAt: n.CreatedAt,
			Mine: n.AuthorID != nil && *n.AuthorID == viewerID,
		}
	}

	return rows, nil
}
