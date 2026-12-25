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
	r = html.New(html.WithExtensions(highlighting.NewHTMLRenderer(), codeBlockExtension{}))

	mathP = parser.New(parser.WithExtensions(highlighting.NewParser(), mathExtension{}))
	mathR = html.New(html.WithExtensions(highlighting.NewHTMLRenderer(), codeBlockExtension{}, mathExtension{}))
)

func Convert(w io.Writer, src []byte, math bool) error {
	if math {
		ctx := parser.NewContext()
		doc := mathP.Parse(src, parser.WithContext(ctx))
		if err, ok := ctx.Get(mathErrorKey).(error); ok {
			return err
		}

		return mathR.Render(w, src, doc)
	}

	return r.Render(w, src, p.Parse(src))
}
