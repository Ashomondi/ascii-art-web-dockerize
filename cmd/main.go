package main

import (
	"log"

	"ascii-art-web/internal/handlers"
	"ascii-art-web/internal/server"
)

func main() {
	// 1. Initialize the Application (Load Templates)
	app, err := handlers.NewApplication()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// 2. Configure the Server
	// We inject the 'app' (logic) into the 'server' (infrastructure)
	port := ":8080"
	srv := server.New(port, app)

	log.Printf("Server starting on http://localhost%s", port)

	// 3. Start the Server
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
