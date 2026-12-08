package main

import (
	"encoding/json"
	"os"
	"strings"
)

// core/site.json, with SITE_URL overriding the url.
type Site struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Mode        string `json:"mode"`
}

func (s Site) private() bool { return s.Mode == "private" }

func loadSite() (site Site, err error) {
	text, err := os.ReadFile("core/site.json")
	if err == nil {
		err = json.Unmarshal(text, &site)
	}
	if url := os.Getenv("SITE_URL"); url != "" {
		site.URL = url
	}
	site.URL = strings.TrimSuffix(site.URL, "/")
	return site, err
}
