// Package bus 封装 NATS 事件总线：发布 + 持久订阅。
package bus

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

type Bus struct {
	nc *nats.Conn
}

// Connect 连接 NATS（带重连）。
func Connect(url string) (*Bus, error) {
	nc, err := nats.Connect(url,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &Bus{nc: nc}, nil
}

func (b *Bus) Close() {
	if b.nc != nil {
		_ = b.nc.Drain()
	}
}

// Publish 把 payload 序列化为 JSON 后发到 subject。
func (b *Bus) Publish(subject string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return b.nc.Publish(subject, data)
}

// Subscribe 以 queue group 订阅（同名 group 内负载均衡，天然支持水平扩容）。
// handler 返回 error 时仅记录日志（生产应接入重试/死信，见 README）。
func (b *Bus) Subscribe(subject, queue string, handler func([]byte) error) error {
	_, err := b.nc.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		if err := handler(msg.Data); err != nil {
			slog.Error("事件处理失败", "subject", subject, "err", err)
		}
	})
	return err
}
