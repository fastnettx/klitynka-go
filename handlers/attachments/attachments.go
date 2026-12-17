package attachments

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Прототип G0, крок 10: файл іде в приватний бакет через диск `media`, а посилання
// підписує диск `media_public` на 15 хвилин — як вкладення в PHP-версії.
// Кожен користувач бачить лише свої файли.
const (
	linkTTL  = 15 * time.Minute
	maxFiles = 10
)

type Upload struct {
	Photo *web.Upload `json:"photo"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(5120)),
	)
}

func dir(user *models.User) string {
	return "prototype/" + strconv.FormatInt(user.ID, 10)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	// Час на початку імені: за алфавітом нові файли йдуть останніми.
	name := fmt.Sprintf("%020d-%s.%s", date.Now(r).UnixNano(), str.Random(16), form.Photo.Extension())
	if _, err := form.Photo.StoreAs(r, storage.Use("media"), dir(models.CurrentUser(r)), name); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Файл завантажено.")
}

type Link struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Links повертає підписані посилання на останні файли користувача, нові першими.
func Links(r *web.Request) ([]Link, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return []Link{}, nil
	}

	var paths []string
	for p, err := range storage.Use("media").Files(r, dir(user)) {
		if err != nil {
			return nil, err
		}
		paths = append(paths, p)
	}
	slices.Sort(paths)
	slices.Reverse(paths)

	links := []Link{}
	for _, p := range paths[:min(len(paths), maxFiles)] {
		url, err := storage.Use("media_public").TemporaryURL(r, p, linkTTL)
		if err != nil {
			return nil, err
		}
		links = append(links, Link{Name: path.Base(p), URL: url})
	}
	return links, nil
}
