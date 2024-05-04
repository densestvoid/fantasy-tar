package tar

import (
	"embed"
	"fmt"
	"html/template"
	"path"
	"strconv"

	"github.com/google/uuid"
)

//go:embed migrations/*.sql
var MigrationFiles embed.FS

//go:embed assets/css/*.css assets/images/* assets/js/*.js
var AssetFiles embed.FS

//go:embed assets/templates
var templateFiles embed.FS

func InitTemplate(names ...string) *template.Template {
	name := path.Base(names[0])

	for i, name := range names {
		names[i] = path.Join("assets/templates", name)
	}

	funcs := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"floatf": func(f float64) string {
			return strconv.FormatFloat(f, 'f', 1, 64)
		},
		"isZeroUUID": func(id uuid.UUID) bool {
			return id == uuid.Nil
		},
	}

	return template.Must(template.New(name).Funcs(funcs).ParseFS(templateFiles, names...))
}

type List[T fmt.Stringer] struct {
	Endpoint string
	Items    []T
}

var ListTemplate = InitTemplate("list.html")
