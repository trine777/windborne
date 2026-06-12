// Command btcpay-mock runs the BTCPay Greenfield mock as a standalone
// container for E2E orchestration (ops_and_deploy §6.1/§6.2).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/windborne/backend/internal/testsupport/btcpaymock"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":18081"
	}
	secret := os.Getenv("BTCPAY_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("BTCPAY_WEBHOOK_SECRET required")
	}
	srv := btcpaymock.New(secret, os.Getenv("PAYMENT_WEBHOOK_URL"))
	log.Printf("btcpay-mock listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}
