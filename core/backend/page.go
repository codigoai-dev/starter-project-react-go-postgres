// Package backend is what core and features share on the server: page loaders, API routes and error statuses.
package backend

import "net/http"

// Request is what a page loader receives.
type Request struct {
	Params map[string]string // the [parts] of the page's path
	User   any
	HTTP   *http.Request // query: HTTP.URL.Query(); context: HTTP.Context()
}

// Loader returns a page's data. It is sent to the browser as JSON, so return only what the page may show.
type Loader func(Request) (any, error)

// Result is what a loader returns when the data also decides the page's title or description.
type Result struct {
	Data        any
	Title       string
	Description string
	NoIndex     bool
}

// Status is an error that shows an error page: return nil, backend.NotFound
type Status int

const (
	Unauthorized Status = http.StatusUnauthorized
	Forbidden    Status = http.StatusForbidden
	NotFound     Status = http.StatusNotFound
)

func (s Status) Error() string { return http.StatusText(int(s)) }

// Routes are an API handler: a method, optionally followed by a sub-path, such as "GET", "POST" or "DELETE {id}".
type Routes map[string]http.HandlerFunc

// Page and API are filled in from the manifests (generated/wiring.go).
type Page struct {
	Path, Label, Area, Title, Description string
	Indexable                             bool
	Loader                                Loader
}

type API struct {
	Path   string
	Routes Routes
}
