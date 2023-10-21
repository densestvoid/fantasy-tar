package tar

import (
	"embed"
	"fmt"
	"html/template"
	"path"
	"strconv"
	"strings"
)

//go:embed assets/js/*.js assets/images/*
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
			return strings.TrimRight(strconv.FormatFloat(f, 'f', 2, 64), ".0")
		},
	}

	return template.Must(template.New(name).Funcs(funcs).ParseFS(templateFiles, names...))
}

type List[T fmt.Stringer] struct {
	Endpoint string
	Items    []T
}

var ListTemplate = InitTemplate("list.html")
