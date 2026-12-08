package main

import "net/http"

// Who is signed in. Return a value with only fields safe to send to the browser, or nil. Call your login feature here.
func user(_ *http.Request) any {
	return nil
}
