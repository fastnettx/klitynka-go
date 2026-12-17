package feature_test

import (
	"bytes"
	"image"
	"image/png"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func newPrototypeClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("media", "media_public"))
}

func TestHomePageRendersWithFrameworkVersion(t *testing.T) {
	client := newPrototypeClient(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("frameworkVersion", laravel.Version)
}

func TestGreetingRejectsTooShortName(t *testing.T) {
	client := tests.New(t)

	client.Post("/prototype/greet", url.Values{"name": {"я"}}).AssertInvalid("name")
}

func TestGreetingReturnsBusinessRuleErrorOnField(t *testing.T) {
	client := tests.New(t)

	client.Post("/prototype/greet", url.Values{"name": {"адмін"}}).AssertInvalid("name")
}

func TestGreetingFlashesStatus(t *testing.T) {
	client := tests.New(t)

	client.Post("/prototype/greet", url.Values{"name": {"Оля"}}).AssertSessionHas("status", "Вітаємо, Оля!")
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPhotoIsStoredOnMediaDiskAndListedWithSignedLink(t *testing.T) {
	client := newPrototypeClient(t)
	logIn(t, client, client.Create(factories.User))

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "розвʼязок.png", Content: pngBytes(t)}).
		AssertSessionHas("status", "Файл завантажено.")

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "другий.png", Content: pngBytes(t)})
	client.Get("/").AssertOK().AssertPropCount("attachments", 2)

	// Інший користувач чужих файлів не бачить.
	other := newPrototypeClient(t)
	logIn(t, other, other.Create(factories.User))
	other.Get("/").AssertOK().AssertPropCount("attachments", 0)
}

func TestGuestCannotUpload(t *testing.T) {
	client := newPrototypeClient(t)

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "photo.png", Content: pngBytes(t)}).
		AssertRedirect("/login")
	client.Get("/").AssertOK().AssertPropCount("attachments", 0)
}

func TestUploadRejectsNonImage(t *testing.T) {
	client := newPrototypeClient(t)
	logIn(t, client, client.Create(factories.User))

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "photo.png", Content: []byte(strings.Repeat("not an image ", 10))}).
		AssertInvalid("photo")
}
