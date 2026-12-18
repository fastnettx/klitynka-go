package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/attachments"
	"app/models"
	"app/tests"
)

// Посилання на файли — як AttachmentLinkTest PHP-версії. Тут один диск підпису,
// media_public (у PHP — s3_public для будь-якого диска з драйвером s3), тож випадок
// «диск r2» окремо не перевіряється; немає й публічного диска без підпису.

// figureRow — рядок рисунка задачі без файлу: для підпису файл не потрібен.
func figureRow(t *testing.T, client *laraveltest.Client, problem models.Problem, path string) models.Attachment {
	t.Helper()
	figure := models.Attachment{
		AttachableType: model.MorphName[models.Problem](), AttachableID: problem.ID,
		Collection: models.CollectionFigures, Disk: attachments.Disk, Path: path,
		OriginalName: "rozvjazok.png", MimeType: "image/png", Size: 30, Position: 1,
	}
	create(t, client, &figure)

	return figure
}

// Хост входить у підпис S3. Посилання, підписане внутрішньою адресою й переписане
// потім, сховище відхилить, тож підписувати треба адресою, яку бачить браузер.
func TestFigureLinkIsSignedForThePublicAddress(t *testing.T) {
	client := tests.New(t,
		laraveltest.Env(map[string]string{
			"MEDIA_ENDPOINT":        "http://minio:9000",
			"MEDIA_PUBLIC_ENDPOINT": "http://localhost:9010",
			"MEDIA_BUCKET":          "workshop",
		}),
		laraveltest.FakeDisk("media"),
	)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	figure := figureRow(t, client, problem, "figures/problem-7/rozvjazok.png")

	link := as(client, teacher).Get(problemPath(problem)).
		AssertOK().
		AssertProp("problem.figures.0.id", figure.ID).
		Prop[string]("problem.figures.0.url")
	assertPublicS3Link(t, link)

	// І в картках списку банку.
	assertPublicS3Link(t, as(client, teacher).Get("/problems").AssertOK().Prop[string]("problems.data.0.figures.0.url"))
}

func assertPublicS3Link(t *testing.T, link string) {
	t.Helper()
	if !strings.HasPrefix(link, "http://localhost:9010/workshop/figures/problem-7/rozvjazok.png?") {
		t.Fatalf("link %q is not signed for the public address", link)
	}
	if strings.Contains(link, "minio") {
		t.Fatalf("link %q mentions the internal host", link)
	}
	query, err := url.ParseQuery(link[strings.Index(link, "?")+1:])
	if err != nil {
		t.Fatal(err)
	}
	if query.Get("X-Amz-Signature") == "" {
		t.Fatalf("link %q has no signature", link)
	}
	// 15 хвилин.
	if expires := query.Get("X-Amz-Expires"); expires != "900" && expires != "899" {
		t.Fatalf("link %q expires in %q seconds, want 900", link, expires)
	}
}

// Без MinIO (підмінений диск підпису — локальний) посилання однаково підписане
// ключем застосунку й обмежене в часі.
func TestFigureLinkOnALocalDiskIsSignedToo(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("media", "media_public"))
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	figureRow(t, client, problem, "figures/problem-7/rozvjazok.png")

	link := as(client, teacher).Get(problemPath(problem)).AssertOK().Prop[string]("problem.figures.0.url")
	if !strings.Contains(link, "signature=") || !strings.Contains(link, "expires=") {
		t.Fatalf("link %q is not signed", link)
	}
}

// Якщо підписати не вдалося, url — null, а сторінка однаково відкривається: рисунок
// покаже «зараз недоступний».
func TestUnsignableFigureLinkIsNullAndThePageStillOpens(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	figureRow(t, client, problem, "../outside.png")

	as(client, teacher).Get(problemPath(problem)).
		AssertOK().
		AssertPropCount("problem.figures", 1).
		AssertProp("problem.figures.0.url", nil)
	as(client, teacher).Get("/problems").
		AssertOK().
		AssertProp("problems.data.0.figures.0.url", nil)
}
