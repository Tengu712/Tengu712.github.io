package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/Tengu712/Tengu712.github.io/internal/index"
	"github.com/Tengu712/Tengu712.github.io/internal/markdown"
	"github.com/Tengu712/Tengu712.github.io/internal/page"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if err := os.RemoveAll("dist"); err != nil {
		return err
	}

	// public下をdistにコピー
	if err := os.CopyFS("dist", os.DirFS("public")); err != nil {
		return err
	}

	idx, err := index.Load("pages/index.json")
	if err != nil {
		return err
	}

	// 常設ページ生成
	for _, v := range idx.Pages {
		html, err := readContent(v.ID, v.Math)
		if err != nil {
			return err
		}

		if err := writeFile(filepath.Join("dist", v.Path(), "index.html"), func(buf *bytes.Buffer) error {
			return page.Render(buf, v.Title, nil, v.Math, html)
		}); err != nil {
			return err
		}
	}

	// 日記ページ生成
	for _, v := range idx.Articles {
		html, err := readContent(v.ID, v.Math)
		if err != nil {
			return err
		}

		if err := writeFile(filepath.Join("dist", v.Path(), "index.html"), func(buf *bytes.Buffer) error {
			return page.Render(buf, v.Title, &v.Date, v.Math, html)
		}); err != nil {
			return err
		}
	}

	// トップページ生成
	return writeFile("dist/index.html", func(buf *bytes.Buffer) error {
		return page.RenderIndex(buf, idx)
	})
}

func readContent(id string, math bool) (template.HTML, error) {
	src, err := os.ReadFile(filepath.Join("pages", id))
	if err != nil {
		return "", err
	}

	if filepath.Ext(id) == ".html" {
		return template.HTML(src), nil
	}

	var content bytes.Buffer
	if err := markdown.Convert(&content, src, math); err != nil {
		return "", fmt.Errorf("%s: %w", id, err)
	}

	return template.HTML(content.String()), nil
}

func writeFile(path string, render func(buf *bytes.Buffer) error) error {
	var buf bytes.Buffer
	if err := render(&buf); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}
