// Command genkeys mints the ed25519 JWT keypair for deployment:
// ACCOUNT_JWT_PRIVATE_KEY (base64 raw private key) and
// GATEWAY_JWT_PUBLIC_KEYS (kid=base64-pubkey set).
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"log"

	"github.com/windborne/backend/internal/shared/auth"
)

func main() {
	kid := flag.String("kid", "", "key id (default: derived auth.KeyID, matching what account signs with)")
	flag.Parse()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	id := *kid
	if id == "" {
		id = auth.KeyID(pub)
	}
	fmt.Printf("ACCOUNT_JWT_PRIVATE_KEY=%s\n", base64.StdEncoding.EncodeToString(priv))
	fmt.Printf("GATEWAY_JWT_PUBLIC_KEYS=%s\n", auth.PublicKeySetFromPrivate(priv, id))
}
