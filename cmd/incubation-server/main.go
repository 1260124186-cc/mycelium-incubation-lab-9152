package main

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/httpapi"
	"example.com/mycelium-incubation-lab/internal/service"
	"example.com/mycelium-incubation-lab/internal/store"
	"log"
	"os"
)

func main() {
	address := os.Getenv("INCUBATION_ADDR")
	if address == "" {
		address = "127.0.0.1:18163"
	}
	repository := store.NewMemoryStore(domain.DefaultChambers())
	application := service.New(repository, nil)
	server := httpapi.New(application)
	if err := server.Bootstrap(context.Background()); err != nil {
		log.Fatal(err)
	}
	log.Printf("mycelium incubation lab listening on %s", address)
	if err := server.Serve(address); err != nil {
		log.Fatal(err)
	}
}
