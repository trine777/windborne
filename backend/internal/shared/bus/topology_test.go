package bus

import (
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/config"
)

func TestDomainStreamsMatchWireSpec(t *testing.T) {
	streams := DomainStreams()
	if len(streams) != 6 {
		t.Fatalf("stream count = %d, want 6", len(streams))
	}
	for _, stream := range streams {
		if stream.Storage != StorageFile {
			t.Fatalf("%s storage = %s", stream.Name, stream.Storage)
		}
		if stream.Replicas != 1 {
			t.Fatalf("%s replicas = %d", stream.Name, stream.Replicas)
		}
		if stream.Duplicates != 2*time.Minute {
			t.Fatalf("%s duplicates = %s", stream.Name, stream.Duplicates)
		}
		if stream.Name != StreamForgeJobs && stream.MaxAge != 7*24*time.Hour {
			t.Fatalf("%s max age = %s", stream.Name, stream.MaxAge)
		}
	}
}

func TestConsumersMatchWireSpec(t *testing.T) {
	consumers := Consumers()
	if len(consumers) != 6 {
		t.Fatalf("consumer count = %d, want 6", len(consumers))
	}
	for _, consumer := range consumers {
		if consumer.MaxDeliver != 5 {
			t.Fatalf("%s max deliver = %d", consumer.Durable, consumer.MaxDeliver)
		}
		if consumer.Durable == "forge-jobs-worker" {
			if consumer.AckWait != 90*time.Second || len(consumer.Backoff) != 0 {
				t.Fatalf("forge worker ack/backoff = %s/%v", consumer.AckWait, consumer.Backoff)
			}
			continue
		}
		if consumer.AckWait != 30*time.Second {
			t.Fatalf("%s ack wait = %s", consumer.Durable, consumer.AckWait)
		}
		if len(consumer.Backoff) != 4 || consumer.Backoff[3] != 2*time.Minute {
			t.Fatalf("%s backoff = %v", consumer.Durable, consumer.Backoff)
		}
	}
}

func TestServiceTopologySlices(t *testing.T) {
	if got := len(StreamsForOwner(config.ServiceNailforge)); got != 2 {
		t.Fatalf("nailforge owned streams = %d, want 2", got)
	}
	if got := len(ConsumersForService(config.ServiceCommerce)); got != 2 {
		t.Fatalf("commerce consumers = %d, want 2", got)
	}
	if got := len(ConsumersForService(config.ServicePayment)); got != 0 {
		t.Fatalf("payment consumers = %d, want 0", got)
	}
}
