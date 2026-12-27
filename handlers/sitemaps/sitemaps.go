// Package sitemaps — `sitemap.xml`: відкриті сторінки для пошуковика.
package sitemaps

import (
	"encoding/xml"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/actions/freelearning"
	"app/actions/nmt"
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

// Show — лендінг, юридичні сторінки, опубліковані головоломки й тести НМТ. Вимкнений розділ у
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

	exams, err := nmtURLs(r, base)
	if err != nil {
		return web.Fail(err)
	}
	set.URLs = append(set.URLs, exams...)

	set.URLs = append(set.URLs, entry{Loc: base + "/teach"})

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

// nmtURLs — «Підготовка до НМТ»: список, опубліковані тести й калькулятор, якщо для
// нього внесено коефіцієнти.
func nmtURLs(r *web.Request, base string) ([]entry, error) {
	enabled, err := nmt.Enabled(r)
	if err != nil || !enabled {
		return nil, err
	}
	tests, err := nmt.Sitemap(r)
	if err != nil {
		return nil, err
	}
	calculator, err := nmt.HasCoefficients(r)
	if err != nil {
		return nil, err
	}

	urls := []entry{{Loc: base + "/nmt"}}
	if calculator {
		urls = append(urls, entry{Loc: base + "/nmt/calculator"})
	}
	for _, id := range tests {
		urls = append(urls, entry{Loc: fmt.Sprintf("%s/nmt/tests/%d", base, id)})
	}

	return urls, nil
}
