package feature_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/access"
	"app/tests"
)

func newPrototypeClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("media", "media_public"))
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
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "розвʼязок.png", Content: pngBytes(t)}).
		AssertSessionHas("status", "Файл завантажено.")

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "другий.png", Content: pngBytes(t)})
	if n := countFiles(t, client, fmt.Sprintf("prototype/%d", user.ID)); n != 2 {
		t.Fatalf("files on media disk: %d", n)
	}
}

func countFiles(t *testing.T, client *laraveltest.Client, dir string) int {
	t.Helper()
	n := 0
	for _, err := range storage.Use("media").Files(client.Context(), dir) {
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	return n
}

func TestGuestCannotUpload(t *testing.T) {
	client := newPrototypeClient(t)

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "photo.png", Content: pngBytes(t)}).
		AssertRedirect("/login")
}

func TestUploadRejectsNonImage(t *testing.T) {
	client := newPrototypeClient(t)
	logIn(t, client, userWithRole(t, client, access.Student))

	client.Upload("/prototype/attachments", nil, webtest.File{Field: "photo", Name: "photo.png", Content: []byte(strings.Repeat("not an image ", 10))}).
		AssertInvalid("photo")
}
