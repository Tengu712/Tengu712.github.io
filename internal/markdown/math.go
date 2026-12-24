package markdown

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

var kindMathInline = ast.NewNodeKind("MathInline")

var mathErrorKey = parser.NewContextKey()

func addMathError(ctx parser.Context, source []byte, pos int, message string) {
	line := bytes.Count(source[:pos], []byte{'\n'}) + 1
	err, _ := ctx.Get(mathErrorKey).(error)
	ctx.Set(mathErrorKey, errors.Join(err, fmt.Errorf("%s: %d", message, line)))
}

type mathInline struct {
	ast.BaseInline
	value text.MultiLineValue
}

func (n *mathInline) Kind() ast.NodeKind {
	return kindMathInline
}

func (n *mathInline) Dump(_ []byte) *ast.NodeDump {
	return ast.NewNodeDump(n, map[string]any{"Value": n.value})
}

type mathInlineParser struct{}

func (p mathInlineParser) Trigger() []byte {
	return []byte{'$'}
}

func (p mathInlineParser) Parse(_ ast.Node, block text.Reader, ctx parser.Context) ast.Node {
	_, start := block.PeekLine()

	for {
		block.Advance(1)
		switch block.Peek() {
		case text.EOF:
			addMathError(ctx, block.Source(), start.Start, "unclosed $")
			return nil
		case '\\':
			block.Advance(1)
		case '$':
			_, stop := block.Position()
			block.Advance(1)
			n := &mathInline{value: block.ValueBetween(start.Start+1, stop.Start)}
			n.Init(n)
			return n
		}
	}
}

type mathExtension struct{}

func (e mathExtension) ParserOptions(_ *parser.Config) []parser.Option {
	return []parser.Option{
		parser.WithInlineParsers(util.Prioritized[parser.InlineParser](mathInlineParser{}, 600)),
	}
}

func (e mathExtension) RendererOptions(_ *html.Config) []html.Option {
	return []html.Option{
		html.WithNodeRenderer(kindMathInline, renderMathInline()),
	}
}

func renderMathInline() html.NodeRenderer {
	return html.NodeRendererFunc(func(w io.Writer, source []byte, node ast.Node, entering bool, _ renderer.Context) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		_, err := fmt.Fprintf(
			w,
			`<span class="math-inline">%s</span>`,
			util.EscapeHTML(node.(*mathInline).value.Bytes(source)),
		)
		return ast.WalkContinue, err
	})
}
