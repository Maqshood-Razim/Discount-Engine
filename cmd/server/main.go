package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"discount-engine/config"
	"discount-engine/engine"
	"discount-engine/handlers"
)

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	rulesFile := flag.String("rules", "rules.json", "path to rules JSON file")
	flag.Parse()

	config.InitDB()

	eng := engine.NewEngine()

	if _, err := os.Stat(*rulesFile); err == nil {
		if err := eng.LoadAndPersistFromFile(*rulesFile); err != nil {
			log.Printf("Warning: failed loading rules file: %v", err)
		} else {
			log.Printf("Loaded rules from %s", *rulesFile)
		}
	} else {
		if err := eng.LoadRulesFromDB(); err != nil {
			log.Printf("Warning: no rules loaded from DB: %v", err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/apply-discount", handlers.NewApplyHandler(eng))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "OK")
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Server running on %s", addr)

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
