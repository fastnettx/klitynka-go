// Package sitemaps — `sitemap.xml`: відкриті сторінки для пошуковика.
package sitemaps

import (
	"encoding/xml"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/actions/freelearning"
	"app/actions/puzzles"
)

type urlSet struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	URLs    []entry  `xml:"url"`
}

type entry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// Show — лендінг, юридичні сторінки й опубліковані головоломки. Вимкнений розділ у
// карту не потрапляє: його сторінки відповідають 404.
func Show(r *web.Request) *web.Response {
	base := config.From(r).App.URL
	set := urlSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  []entry{{Loc: base + "/"}, {Loc: base + "/terms"}, {Loc: base + "/privacy"}},
	}

	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if enabled {
		published, err := puzzles.Sitemap(r)
		if err != nil {
			return web.Fail(err)
		}
		set.URLs = append(set.URLs, entry{Loc: base + "/puzzles"})
		for _, puzzle := range published {
			set.URLs = append(set.URLs, entry{
				Loc:     base + puzzles.Path(puzzle.ID, puzzle.Title),
				LastMod: puzzle.UpdatedAt.UTC().Format(time.DateOnly),
			})
		}
	}

	free, err := freelearning.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if free {
		set.URLs = append(set.URLs, entry{Loc: base + "/school"})
	}

	set.URLs = append(set.URLs, entry{Loc: base + "/teach"})

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
