// Package page はHTMLファイルの描画に関するパッケージ
package page

import (
	"embed"
	"html/template"
	"io"

	"github.com/Tengu712/Tengu712.github.io/internal/index"
)

//go:embed index.html page.html head.html math.html
var templates embed.FS
var indexTemplate = template.Must(template.ParseFS(templates, "index.html", "head.html"))
var pageTemplate = template.Must(template.ParseFS(templates, "page.html", "head.html", "math.html"))

func RenderIndex(w io.Writer, idx index.Index) error {
	return indexTemplate.Execute(w, idx)
}

func Render(w io.Writer, title string, date *string, math bool, content template.HTML) error {
	type parameters struct {
		Title   string
		Date    *string
		Math    bool
		Content template.HTML
	}

	return pageTemplate.Execute(w, parameters{title, date, math, content})
}
