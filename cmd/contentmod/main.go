// Command contentmod runs the ContentMod moderation workflow service.
package main

import (
	"flag"
	"log"
	"net/http"

	"contentmod/internal/auto"
	"contentmod/internal/console"
	"contentmod/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "data directory")
	flag.Parse()

	state := store.NewState(*dataDir)
	if err := state.Load(); err != nil {
		log.Fatalf("load state: %v", err)
	}
	if len(state.Rules()) == 0 {
		auto.PublishRule(state, "default-moderation", 60)
	}
	api := console.NewAPI(state)

	log.Printf("ContentMod listening on %s (data: %s)", *addr, *dataDir)
	if err := http.ListenAndServe(*addr, api.Router()); err != nil {
		log.Fatal(err)
	}
}
