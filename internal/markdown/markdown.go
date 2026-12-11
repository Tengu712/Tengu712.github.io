// Package markdown はMarkdownファイルの解析に関するパッケージ
package markdown

import (
	"io"

	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

var (
	p = parser.New(parser.WithExtensions(highlighting.NewParser()))
	r = html.New(html.WithExtensions(highlighting.NewHTMLRenderer()))
)

func Convert(w io.Writer, src []byte) error {
	return r.Render(w, src, p.Parse(src))
}
