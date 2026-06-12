// Package paymentclient is the Commerce->Payment sync REST adapter
// (POST /internal/intents over internalclient with X-Internal-Token).
package paymentclient

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/usecase"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/internalclient"
)

type Client struct {
	inner internalclient.Client
}

func New(baseURL, internalToken string) Client {
	return Client{inner: internalclient.Client{
		BaseURL:       baseURL,
		InternalToken: internalToken,
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
	}}
}

type intentResponse struct {
	IntentID    string         `json:"intent_id"`
	ProviderRef string         `json:"provider_ref"`
	PayInfo     domain.PayInfo `json:"pay_info"`
	ExpiresAt   time.Time      `json:"expires_at"`
}

func (c Client) CreateIntent(ctx context.Context, orderNo, expectedAmount, provider string) (usecase.IntentResult, error) {
	var resp intentResponse
	err := c.inner.Post(ctx, "/internal/intents", map[string]string{
		"order_no":        orderNo,
		"expected_amount": expectedAmount,
		"provider":        provider,
	}, &resp)
	if err != nil {
		reason := "provider_unavailable"
		var apiErr internalclient.Error
		if errors.As(err, &apiErr) && apiErr.Code == httpapi.CodeErrAmountSlotExhaust {
			reason = "slot_exhausted"
		}
		return usecase.IntentResult{}, &usecase.IntentCreateError{Reason: reason, Cause: err}
	}
	return usecase.IntentResult{
		IntentID:  resp.IntentID,
		PayInfo:   resp.PayInfo,
		ExpiresAt: resp.ExpiresAt,
	}, nil
}
