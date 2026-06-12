// Package httpx 提供统一的 JSON 响应与服务间 REST 客户端。
package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// OK / Fail 统一响应包裹。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "data": data})
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"ok": false, "error": msg})
}

// Health 标准健康检查 handler。
func Health(service string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "service": service, "status": "healthy"})
	}
}

// Client 是服务间调用用的轻客户端。
type Client struct{ http *http.Client }

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

// PostJSON 向内部服务发 JSON 请求并把响应的 data 解析进 out。
func (cl *Client) PostJSON(url string, body, out any) error {
	buf, _ := json.Marshal(body)
	resp, err := cl.http.Post(url, "application/json", bytes.NewReader(buf))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decode(resp, out)
}

// GetJSON 向内部服务发 GET 请求并解析 data。
func (cl *Client) GetJSON(url string, out any) error {
	resp, err := cl.http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decode(resp, out)
}

func decode(resp *http.Response, out any) error {
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("上游 %d: %s", resp.StatusCode, string(raw))
	}
	if out == nil {
		return nil
	}
	var env struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	if !env.OK {
		return fmt.Errorf("上游错误: %s", env.Error)
	}
	if len(env.Data) == 0 {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}
