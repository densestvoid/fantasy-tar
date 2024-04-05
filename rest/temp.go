package rest

import (
	"html/template"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
)

func InitSessionTemplate(filename string) *template.Template {
	return tar.InitTemplate("base.html", "authed-base.html", filename)
}

func InitSeasonTemplate(filename string) *template.Template {
	return tar.InitTemplate("base.html", "authed-base.html", "seasons/base.html", filename)
}
