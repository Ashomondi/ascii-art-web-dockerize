// Package server
package server

import (
	"net/http"
	"time"

	"ascii-art-web-dockerize/internal/handlers"
)

// New returns a configured HTTP server with timeouts and routes.
func New(addr string, app *handlers.Application) *http.Server {
	mux := http.NewServeMux()

	// 1. Register Static Files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static", fs))

	// 2. Register Application Routes
	// Note: We are calling the method on the app struct
	mux.HandleFunc("/", app.Home)
	mux.HandleFunc("/ascii-art", app.ASCII)

	// 3. Create the Server with Timeouts (Safety Best Practice)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,  // max time to read request from the client
		WriteTimeout: 10 * time.Second,  // max time to write response to the client
		IdleTimeout:  120 * time.Second, // max time for connections using Keep-Alive
	}

	return srv
}
