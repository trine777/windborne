package internalclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
)

type Client struct {
	BaseURL       string
	InternalToken string
	HTTPClient    *http.Client
}

type Error struct {
	StatusCode int
	Code       string
	Message    string
}

func (e Error) Error() string {
	return fmt.Sprintf("internal request failed: status=%d code=%s message=%s", e.StatusCode, e.Code, e.Message)
}

func (c Client) Get(ctx context.Context, path string, out any) error {
	return c.DoJSON(ctx, http.MethodGet, path, nil, out)
}

func (c Client) Post(ctx context.Context, path string, in any, out any) error {
	return c.DoJSON(ctx, http.MethodPost, path, in, out)
}

func (c Client) DoJSON(ctx context.Context, method string, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		payload, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.InternalToken != "" {
		req.Header.Set("X-Internal-Token", c.InternalToken)
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return decodeError(resp)
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}
	return nil
}

func (c Client) url(path string) string {
	base := strings.TrimRight(c.BaseURL, "/")
	if strings.HasPrefix(path, "/") {
		return base + path
	}
	return base + "/" + path
}

func decodeError(resp *http.Response) error {
	var body httpapi.ErrorBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Error{StatusCode: resp.StatusCode, Code: "HTTPError", Message: resp.Status}
	}
	return Error{StatusCode: resp.StatusCode, Code: body.Error.Code, Message: body.Error.Message}
}
