// Package index はindex.jsonの解析に関するパッケージ
package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Index struct {
	Pages    []Page    `json:"pages"`
	Articles []Article `json:"articles"`
}

type Page struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Math  bool   `json:"math"`
}

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Date  string `json:"date"`
	Math  bool   `json:"math"`
}

func (p Page) Path() string {
	return strings.TrimSuffix(p.ID, filepath.Ext(p.ID))
}

func (a Article) Path() string {
	return strings.TrimSuffix(a.ID, filepath.Ext(a.ID))
}

func Load(path string) (Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Index{}, err
	}

	var idx Index
	err = json.Unmarshal(data, &idx)
	return idx, err
}
