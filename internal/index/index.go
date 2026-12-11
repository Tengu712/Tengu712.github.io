// Package index はindex.jsonの解析に関するパッケージ
package index

import (
	"encoding/json"
	"os"
)

type Index struct {
	Pages    []Page    `json:"pages"`
	Articles []Article `json:"articles"`
}

type Page struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Date  string `json:"date"`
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
