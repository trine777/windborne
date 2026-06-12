package entitlement

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/windborne/backend/internal/shared/internalclient"
)

type CommerceOrdersClient struct {
	client internalclient.Client
}

func NewCommerceOrdersClient(client internalclient.Client) CommerceOrdersClient {
	return CommerceOrdersClient{client: client}
}

func (c CommerceOrdersClient) PaidOrderByAsset(ctx context.Context, accountID string, assetRef string) (bool, string, *time.Time, error) {
	query := url.Values{}
	query.Set("account_id", accountID)
	query.Set("asset_ref", assetRef)

	var out commerceOrderResponse
	if err := c.client.Get(ctx, "/internal/orders/by-asset?"+query.Encode(), &out); err != nil {
		var clientErr internalclient.Error
		if errors.As(err, &clientErr) && clientErr.StatusCode == http.StatusNotFound {
			return false, "", nil, nil
		}
		return false, "", nil, err
	}
	return true, out.Status, out.PaidAt, nil
}

type commerceOrderResponse struct {
	OrderNo string     `json:"order_no"`
	Status  string     `json:"status"`
	PaidAt  *time.Time `json:"paid_at,omitempty"`
}
