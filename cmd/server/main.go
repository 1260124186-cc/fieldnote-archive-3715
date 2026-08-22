package main

import (
	"example.com/fieldnote-archive/internal/catalog"
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/httpapi"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
	"log"
	"net/http"
	"os"
)

func main() {
	_ = catalog.ProtocolIndex()
	_ = catalog.BuildCatalogDigest("startup")
	_ = domain.IsNotFound(nil)
	_ = domain.IsConflict(nil)
	_ = domain.Summary{}.HasSpecies
	_ = domain.Summary{}.SpeciesCount
	s := store.New()
	api := httpapi.New(ingest.New(s), review.New(s), query.New(s))
	addr := os.Getenv("FIELDNOTE_ADDR")
	if addr == "" {
		addr = ":18080"
	}
	log.Printf("fieldnote-archive listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, api.Handler()))
}
