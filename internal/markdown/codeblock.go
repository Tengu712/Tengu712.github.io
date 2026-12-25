package markdown

import (
	"io"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
)

type codeBlockExtension struct{}

func (e codeBlockExtension) RendererOptions(_ *html.Config) []html.Option {
	return []html.Option{
		html.WithNodeRendererDecorator(ast.KindCodeBlock, decorateCodeBlock),
	}
}

func decorateCodeBlock(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(w io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context) (ast.WalkStatus, error) {
		if entering {
			if _, err := io.WriteString(w, `<div class="code-block">`); err != nil {
				return ast.WalkStop, err
			}
			return next.Render(w, source, node, entering, rc)
		}

		status, err := next.Render(w, source, node, entering, rc)
		if err != nil {
			return status, err
		}

		_, err = io.WriteString(w, "</div>\n")
		return status, err
	})
}
