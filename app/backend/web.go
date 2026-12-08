package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"project/core/backend"
)

var params = strings.NewReplacer("[", "{", "]", "}")

// handler puts it together: files, API routes, pages, robots and sitemap.
func handler(site Site, pages []backend.Page, apis []backend.API) http.Handler {
	mux := http.NewServeMux()
	for _, api := range apis {
		for key, run := range api.Routes {
			method, sub, _ := strings.Cut(key, " ")
			route := params.Replace(api.Path)
			if sub != "" {
				route += "/" + params.Replace(sub)
			}
			mux.HandleFunc(method+" "+route, run)
		}
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { apiError(w, http.StatusNotFound) })
	addPages(mux, site, pages)

	static := os.Getenv("STATIC_DIR")
	if static == "" {
		static = "dist/client"
	}
	return recovered(site, sameOrigin(site, files(static, mux)))
}

// Serves a built file if there is one; everything else goes on.
func files(dir string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean("/" + r.URL.Path)
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && name != "/index.html" {
			file := filepath.Join(dir, filepath.FromSlash(name))
			if info, err := os.Stat(file); err == nil && info.Mode().IsRegular() {
				http.ServeFile(w, r, file)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Refuses changes sent from another website. The sender must match this request's scheme, host and port,
// or the site's public address (which covers a proxy that handles HTTPS in front of the app).
func sameOrigin(site Site, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		safe := slices.Contains([]string{http.MethodGet, http.MethodHead, http.MethodOptions}, r.Method)
		if !safe && origin != "" && strings.HasPrefix(r.URL.Path, "/api/") {
			scheme := "http://"
			if r.TLS != nil {
				scheme = "https://"
			}
			from := originOf(origin)
			if from == "" || (from != originOf(scheme+r.Host) && from != originOf(site.URL)) {
				apiError(w, http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// scheme://host[:port], without a default port; empty if it is not an address.
func originOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme == "" || parsed.Hostname() == "" {
		return ""
	}
	port := parsed.Port()
	if port == "" || (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
		port = ""
	} else {
		port = ":" + port
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Hostname() + port)
}

// A crash answers with a fixed message; details stay in the server log.
func recovered(site Site, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if problem := recover(); problem != nil {
				log.Printf("%s %s failed: %v", r.Method, r.URL.Path, problem)
				if strings.HasPrefix(r.URL.Path, "/api/") {
					apiError(w, http.StatusInternalServerError)
				} else {
					send(w, r, site, blank(http.StatusInternalServerError), nil, backend.Result{})
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func apiError(w http.ResponseWriter, status int) {
	message := "Request failed"
	if status == http.StatusNotFound {
		message = "Not found"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
