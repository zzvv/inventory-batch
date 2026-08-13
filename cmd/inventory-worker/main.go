package main

import (
	"log"
	"net/http"

	"github.com/zzvv/inventory-batch/internal/inventory"
)

func main() {
	queue := &inventory.Queue{}
	service := inventory.NewService(queue)
	log.Fatal(http.ListenAndServe(":8080", inventory.NewHandler(service)))
}
