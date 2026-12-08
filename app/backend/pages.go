// Wiring for pages: one route per manifest page, plus robots, sitemap and the welcome page.
package main

import (
	"encoding/json"
	"errors"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"project/core/backend"
)

const vite = "http://localhost:5173"

var paramNames = regexp.MustCompile(`\[(\w+)\]`)

type state struct {
	Status int               `json:"status"`
	Route  string            `json:"route"`
	Data   any               `json:"data"`
	Params map[string]string `json:"params"`
	User   any               `json:"user"`
}

type head struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Canonical   *string `json:"canonical"`
}

func blank(status int) state { return state{Status: status, Params: map[string]string{}} }

func addPages(mux *http.ServeMux, site Site, pages []backend.Page) {
	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		body := "User-agent: *\nDisallow: /api/\nSitemap: " + site.URL + "/sitemap.xml\n"
		if site.private() {
			body = "User-agent: *\nDisallow: /\n"
		}
		text(w, "text/plain", body)
	})
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
		text(w, "application/xml", sitemap(site, pages))
	})
	// The bare-project manual. Delete welcome.html when you build the home page.
	if welcome, err := os.ReadFile("welcome.html"); err == nil {
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { text(w, "text/html", string(welcome)) })
	}
	for _, page := range pages {
		route := params.Replace(page.Path)
		if route == "/" {
			route = "/{$}"
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) { show(w, r, site, page) })
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		send(w, r, site, blank(http.StatusNotFound), nil, backend.Result{})
	})
}

func show(w http.ResponseWriter, r *http.Request, site Site, page backend.Page) {
	values := map[string]string{}
	for _, name := range paramNames.FindAllStringSubmatch(page.Path, -1) {
		values[name[1]] = r.PathValue(name[1])
	}
	current := state{Status: http.StatusOK, Route: page.Path, Params: values, User: user(r)}
	var result backend.Result
	if page.Loader != nil {
		data, err := page.Loader(backend.Request{Params: values, User: current.User, HTTP: r})
		if err != nil {
			var status backend.Status
			if !errors.As(err, &status) || (status != backend.Unauthorized && status != backend.Forbidden && status != backend.NotFound) {
				log.Printf("Page %s failed: %v", page.Path, err)
				status = http.StatusInternalServerError
			}
			send(w, r, site, blank(int(status)), nil, backend.Result{})
			return
		}
		if full, ok := data.(backend.Result); ok {
			result, data = full, full.Data
		}
		current.Data = data
	}
	send(w, r, site, current, &page, result)
}

func headFor(r *http.Request, site Site, status int, page *backend.Page, result backend.Result) head {
	if status != http.StatusOK || page == nil {
		return head{Title: "Error " + strconv.Itoa(status), Description: site.Description}
	}
	title := first(result.Title, page.Title, page.Label)
	if title == "" {
		title = site.Name
	} else {
		title += " · " + site.Name
	}
	found := head{Title: title, Description: first(result.Description, page.Description, site.Description)}
	if page.Indexable && !result.NoIndex && !site.private() {
		canonical := site.URL + r.URL.EscapedPath()
		found.Canonical = &canonical
	}
	return found
}

func send(w http.ResponseWriter, r *http.Request, site Site, current state, page *backend.Page, result backend.Result) {
	found := headFor(r, site, current.Status, page, result)
	w.Header().Set("Vary", "x-page")
	// In-place navigation asks for the page's data instead of HTML.
	data, err := json.Marshal(current) // writes "<" as \u003c, so data can't close the script tag
	if err != nil {
		panic(err)
	}
	if r.Header.Get("x-page") != "" {
		w.Header().Set("x-page", "1")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(current.Status)
		json.NewEncoder(w).Encode(map[string]any{"state": json.RawMessage(data), "head": found})
		return
	}
	body, err := document(current, found, data)
	if err != nil {
		log.Printf("Page template missing (run npm run build, or npm run dev): %v", err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(current.Status)
	io.WriteString(w, body)
}

func document(current state, found head, data []byte) (string, error) {
	tags := "<title>" + html.EscapeString(found.Title) + "</title>\n  " +
		`<meta name="description" content="` + html.EscapeString(found.Description) + `">` + "\n  "
	if found.Canonical == nil {
		tags += `<meta name="robots" content="noindex, nofollow">`
	} else {
		tags += `<link rel="canonical" href="` + html.EscapeString(*found.Canonical) + `">`
	}
	var template []byte
	var app string
	var err error
	if os.Getenv("APP_DEV") == "1" {
		template, err = os.ReadFile("index.html")
		template = []byte(strings.Replace(strings.ReplaceAll(string(template), `src="/`, `src="`+vite+`/`),
			"<!--head-->", "<!--head-->\n  "+`<script type="module" src="`+vite+`/@vite/client"></script>`, 1))
	} else {
		template, err = os.ReadFile("dist/client/index.html")
		if extra, missing := os.ReadFile("dist/head.html"); missing == nil {
			tags += string(extra)
		}
		if current.Status == http.StatusOK && current.User == nil {
			// The file names are what encodeURIComponent makes of the path.
			if prebuilt, missing := os.ReadFile("dist/pages/" + url.QueryEscape(current.Route) + ".html"); missing == nil {
				app = string(prebuilt)
			}
		}
	}
	// One pass, so text inside the data or a page is never treated as a placeholder.
	return strings.NewReplacer("<!--head-->", tags, "<!--app-->", app,
		"<!--state-->", `<script type="application/json" id="state">`+string(data)+"</script>").Replace(string(template)), err
}

func sitemap(site Site, pages []backend.Page) string {
	var paths []string
	if !site.private() {
		for _, page := range pages {
			if page.Indexable && !strings.Contains(page.Path, "[") {
				paths = append(paths, page.Path)
			}
		}
		paths = append(paths, extraPaths...)
	}
	var urls strings.Builder
	for _, path := range paths {
		urls.WriteString("<url><loc>" + html.EscapeString(site.URL+path) + "</loc></url>")
	}
	return `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
		urls.String() + "</urlset>"
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func text(w http.ResponseWriter, kind, body string) {
	w.Header().Set("Content-Type", kind+"; charset=utf-8")
	io.WriteString(w, body)
}
