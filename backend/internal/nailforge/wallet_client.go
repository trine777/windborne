package nailforge

import (
	"context"
	"errors"

	"github.com/windborne/backend/internal/shared/internalclient"
)

// Wallet errors mapped from the account service closed set (api_spec §1.2).
var (
	WalletErrNoFreeQuota  = errors.New("ErrNoFreeQuota")
	WalletErrInsufficient = errors.New("ErrInsufficient")
	WalletErrResNotHeld   = errors.New("ErrResNotHeld")
	WalletErrUnknownRes   = errors.New("ErrUnknownRes")
)

type Reservation struct {
	ID   string
	Kind string // paid|free
}

// WalletClient is the Forge→Wallet sync port (the only sync wallet path).
// Implementations mirror account REST §1.2; nailforge never imports the
// account package.
type WalletClient interface {
	Reserve(ctx context.Context, accountID string, amount int64, refNo string) (Reservation, error)
	ReserveFree(ctx context.Context, accountID, refNo string) (Reservation, error)
	Commit(ctx context.Context, reservationID string) error
	CommitFree(ctx context.Context, reservationID string) error
	Release(ctx context.Context, reservationID string) error
	ReleaseFree(ctx context.Context, reservationID string) error
}

// HTTPWalletClient calls the account service wallet endpoints.
type HTTPWalletClient struct {
	client internalclient.Client
}

func NewHTTPWalletClient(client internalclient.Client) HTTPWalletClient {
	return HTTPWalletClient{client: client}
}

type reservationResponse struct {
	ReservationID string `json:"reservation_id"`
	Kind          string `json:"kind"`
}

func (c HTTPWalletClient) Reserve(ctx context.Context, accountID string, amount int64, refNo string) (Reservation, error) {
	var resp reservationResponse
	err := c.client.Post(ctx, "/internal/wallet/reserve", map[string]any{
		"account_id": accountID, "amount": amount, "ref_no": refNo,
	}, &resp)
	if err != nil {
		return Reservation{}, mapWalletError(err)
	}
	return Reservation{ID: resp.ReservationID, Kind: ReservationKindPaid}, nil
}

func (c HTTPWalletClient) ReserveFree(ctx context.Context, accountID, refNo string) (Reservation, error) {
	var resp reservationResponse
	err := c.client.Post(ctx, "/internal/wallet/reserve-free", map[string]any{
		"account_id": accountID, "ref_no": refNo,
	}, &resp)
	if err != nil {
		return Reservation{}, mapWalletError(err)
	}
	return Reservation{ID: resp.ReservationID, Kind: ReservationKindFree}, nil
}

func (c HTTPWalletClient) Commit(ctx context.Context, reservationID string) error {
	return c.transition(ctx, "/internal/wallet/commit", reservationID)
}

func (c HTTPWalletClient) CommitFree(ctx context.Context, reservationID string) error {
	return c.transition(ctx, "/internal/wallet/commit-free", reservationID)
}

func (c HTTPWalletClient) Release(ctx context.Context, reservationID string) error {
	return c.transition(ctx, "/internal/wallet/release", reservationID)
}

func (c HTTPWalletClient) ReleaseFree(ctx context.Context, reservationID string) error {
	return c.transition(ctx, "/internal/wallet/release-free", reservationID)
}

func (c HTTPWalletClient) transition(ctx context.Context, path, reservationID string) error {
	err := c.client.Post(ctx, path, map[string]string{"reservation_id": reservationID}, nil)
	if err != nil {
		return mapWalletError(err)
	}
	return nil
}

func mapWalletError(err error) error {
	var clientErr internalclient.Error
	if !errors.As(err, &clientErr) {
		return err
	}
	switch clientErr.Code {
	case "ErrNoFreeQuota":
		return WalletErrNoFreeQuota
	case "ErrInsufficient":
		return WalletErrInsufficient
	case "ErrResNotHeld":
		return WalletErrResNotHeld
	case "ErrUnknownRes":
		return WalletErrUnknownRes
	default:
		return err
	}
}
