// Command vmq-mock runs the V免签 mock server as a standalone container
// for E2E orchestration (ops_and_deploy §6.1/§6.2).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/windborne/backend/internal/testsupport/vmqmock"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":18080"
	}
	key := os.Getenv("VMQ_KEY")
	if key == "" {
		log.Fatal("VMQ_KEY required")
	}
	srv := vmqmock.New(key, os.Getenv("PAYMENT_WEBHOOK_URL"))
	log.Printf("vmq-mock listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}
