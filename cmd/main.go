package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"ascii-art-web-dockerize/internal/handlers"
	"ascii-art-web-dockerize/internal/server"
)

// These variables are populated at build time via -ldflags
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

func main() {
	// Parse flags (e.g., ./server -version)
	displayVersion := flag.Bool("version", false, "Display version and exit")
	flag.Parse()

	if *displayVersion {
		fmt.Printf("Version:    %s\n", Version)
		fmt.Printf("Commit:     %s\n", Commit)
		fmt.Printf("Build Time: %s\n", BuildTime)
		os.Exit(0)
	}

	// 1. Initialize the Application (Load Templates)
	log.Printf("Starting %s (Commit: %s, Built: %s)", Version, Commit, BuildTime)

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
