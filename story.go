package main

import (
	"encoding/json"
	"os"
)

type Page struct {
	Lines []string `json:"lines"`
}

func loadStory(filename string) ([]Page, error) {
	var pages []Page

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	return pages, nil
}
