package home

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/accounts"
	"app/actions/puzzles"
	"app/content"
)

// latestPuzzles — скільки головоломок показує блок «Спробуйте головоломку».
const latestPuzzles = 3

// Show — лендінг для гостя; хто вже увійшов, іде на свій домашній екран.
func Show(r *web.Request) *web.Response {
	if auth.Check(r) {
		return accounts.Home(r)
	}

	cards := []puzzles.Card{}
	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if enabled {
		if cards, err = puzzles.Latest(r, latestPuzzles); err != nil {
			return web.Fail(err)
		}
	}

	app := config.From(r).App
	schemas := []head.Schema{jsonld.Organization{Name: app.Name, URL: app.URL, Logo: app.URL + "/og.png"}}
	if questions := content.Complete(content.FAQ); len(questions) > 0 {
		faq := jsonld.FAQ{}
		for _, question := range questions {
			faq = append(faq, jsonld.Question{Question: question.Question, Answer: question.Answer})
		}
		schemas = append(schemas, faq)
	}
	head.Merge(r, head.Head{Schemas: schemas})

	return inertia.Render("Home", inertia.Props{"faq": content.FAQ, "puzzles": cards})
}
