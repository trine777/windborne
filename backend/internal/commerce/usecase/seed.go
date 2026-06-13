package usecase

import "github.com/windborne/backend/internal/commerce/domain"

// Seed product ids are fixed so the startup seed stays idempotent across
// restarts and the frontend build-time catalogue (web/lib/catalog.ts) can
// reference them. Rows mirror PRICING_AND_BILLING §1 (¥100 / ¥600 8折 /
// ¥1000 6.5折 credits packs + ¥5000 nail pack); the nail_pack asset is
// operator-prepared offline (O11) — asset_ref below is the dev sample.
// ON CONFLICT DO NOTHING: operator edits in the DB win.
const (
	SeedCreditsPack100ID  = "3c8e5b2a-1f64-4d7e-8b93-5a1c7e4f9d03"
	SeedCreditsPackID     = "5d4f1a9c-2b87-4f3e-9a61-0c2d8f5e7a01" // ¥600
	SeedCreditsPack1000ID = "7f2a9d4e-6c31-48b5-a2e7-9b0d3f6c8e04"
	SeedNailPackID        = "9e7b3c61-84d5-4a2f-b1c8-6f0a4d9e2b02"
)

// SeedCatalogue returns the bootstrap catalogue inserted at startup.
func SeedCatalogue() []domain.Product {
	creditsPack := func(id, price string) domain.Product {
		return domain.Product{
			ID:       id,
			Kind:     domain.ProductKindCreditsPack,
			Price:    price,
			Currency: "CNY",
			GrantSpec: map[string]any{
				"amount_rmb": price,
			},
			Purchasable: true,
		}
	}
	return []domain.Product{
		creditsPack(SeedCreditsPack100ID, "100.00"),
		creditsPack(SeedCreditsPackID, "600.00"),
		creditsPack(SeedCreditsPack1000ID, "1000.00"),
		{
			ID:       SeedNailPackID,
			Kind:     domain.ProductKindNailPack,
			Price:    "5000.00",
			Currency: "CNY",
			AssetRef: "nail_packs/workshop-theory-pack-v1.tar.gz",
			GrantSpec: map[string]any{
				"asset_ref": "nail_packs/workshop-theory-pack-v1.tar.gz",
			},
			Purchasable: true,
		},
	}
}
