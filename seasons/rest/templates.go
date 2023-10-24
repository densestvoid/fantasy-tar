package rest

import (
	"io"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
)

type SeasonTemplate struct {
	usersrest.SessionTemplate
}

type seasonData struct {
	Season seasons.PerspectiveSeason
	Data   any
}

func (t *SeasonTemplate) Execute(wr io.Writer, session users.Session, season seasons.PerspectiveSeason, data any) error {
	return t.SessionTemplate.Execute(wr, session, seasonData{
		Season: season,
		Data:   data,
	})
}

func InitTemplate(filename string) SeasonTemplate {
	return SeasonTemplate{
		SessionTemplate: usersrest.SessionTemplate{
			Template: tar.InitTemplate("base.html", "authed-base.html", "seasons/base.html", "seasons/partials/*.html", filename),
		},
	}
}
