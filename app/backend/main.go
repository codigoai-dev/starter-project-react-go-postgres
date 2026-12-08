// Wiring only. Run from the project folder.
package main

import (
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	"project/generated"
)

func main() {
	loadEnv(".env")
	if slices.Contains(os.Args[1:], "--migrate") {
		if err := migrate(); err != nil {
			log.Fatal(err)
		}
		return
	}
	site, err := loadSite()
	if err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler(site, generated.Pages, generated.APIs),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	log.Printf("http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}
