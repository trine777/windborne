package bus

import (
	"time"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/events"
)

const (
	StreamAccount     = "WB_ACCOUNT"
	StreamCommerce    = "WB_COMMERCE"
	StreamPayment     = "WB_PAYMENT"
	StreamEntitlement = "WB_ENTITLEMENT"
	StreamForge       = "WB_FORGE"
	StreamForgeJobs   = "FORGE_JOBS"

	SubjectForgeJobs = "forge.jobs"
	SubjectForgeDLQ  = "forge.jobs.dlq"

	OutboxPollInterval = 200 * time.Millisecond
	OutboxBatchSize    = 100
	OutboxRetention    = 7 * 24 * time.Hour
	OutboxCleanupEvery = time.Hour
	OutboxCleanupBatch = 1000
	OutboxRetryInitial = time.Second
	OutboxRetryMax     = 30 * time.Second
)

type RetentionPolicy string

const (
	RetentionLimits    RetentionPolicy = "limits"
	RetentionWorkQueue RetentionPolicy = "workqueue"
)

type StorageType string

const StorageFile StorageType = "file"

type StreamSpec struct {
	Name       string
	Subjects   []string
	Retention  RetentionPolicy
	MaxAge     time.Duration
	Storage    StorageType
	Replicas   int
	Duplicates time.Duration
}

type ConsumerSpec struct {
	Durable       string
	Service       config.ServiceName
	Stream        string
	FilterSubject string
	AckWait       time.Duration
	MaxDeliver    int
	Backoff       []time.Duration
	DeliverPolicy string
}

func DomainStreams() []StreamSpec {
	week := 7 * 24 * time.Hour
	dupes := 2 * time.Minute
	return []StreamSpec{
		{Name: StreamAccount, Subjects: []string{"account.evt.>"}, Retention: RetentionLimits, MaxAge: week, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
		{Name: StreamCommerce, Subjects: []string{"commerce.evt.>"}, Retention: RetentionLimits, MaxAge: week, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
		{Name: StreamPayment, Subjects: []string{"payment.evt.>"}, Retention: RetentionLimits, MaxAge: week, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
		{Name: StreamEntitlement, Subjects: []string{"entitlement.evt.>"}, Retention: RetentionLimits, MaxAge: week, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
		{Name: StreamForge, Subjects: []string{"forge.evt.>"}, Retention: RetentionLimits, MaxAge: week, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
		{Name: StreamForgeJobs, Subjects: []string{SubjectForgeJobs, SubjectForgeDLQ}, Retention: RetentionWorkQueue, Storage: StorageFile, Replicas: 1, Duplicates: dupes},
	}
}

func Consumers() []ConsumerSpec {
	domainBackoff := []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute}
	return []ConsumerSpec{
		{
			Durable:       "commerce-payment_settled",
			Service:       config.ServiceCommerce,
			Stream:        StreamPayment,
			FilterSubject: events.SubjectFor(events.OwnerPayment, events.EventPaymentSettled),
			AckWait:       30 * time.Second,
			MaxDeliver:    5,
			Backoff:       domainBackoff,
			DeliverPolicy: "all",
		},
		{
			Durable:       "commerce-payment_intent_expired",
			Service:       config.ServiceCommerce,
			Stream:        StreamPayment,
			FilterSubject: events.SubjectFor(events.OwnerPayment, events.EventPaymentIntentExpired),
			AckWait:       30 * time.Second,
			MaxDeliver:    5,
			Backoff:       domainBackoff,
			DeliverPolicy: "all",
		},
		{
			Durable:       "account-order_fulfilled",
			Service:       config.ServiceAccount,
			Stream:        StreamCommerce,
			FilterSubject: events.SubjectFor(events.OwnerCommerce, events.EventOrderFulfilled),
			AckWait:       30 * time.Second,
			MaxDeliver:    5,
			Backoff:       domainBackoff,
			DeliverPolicy: "all",
		},
		{
			Durable:       "entitlement-order_fulfilled",
			Service:       config.ServiceEntitlement,
			Stream:        StreamCommerce,
			FilterSubject: events.SubjectFor(events.OwnerCommerce, events.EventOrderFulfilled),
			AckWait:       30 * time.Second,
			MaxDeliver:    5,
			Backoff:       domainBackoff,
			DeliverPolicy: "all",
		},
		{
			Durable:       "forge-credits_released",
			Service:       config.ServiceNailforge,
			Stream:        StreamAccount,
			FilterSubject: events.SubjectFor(events.OwnerAccount, events.EventCreditsReleased),
			AckWait:       30 * time.Second,
			MaxDeliver:    5,
			Backoff:       domainBackoff,
			DeliverPolicy: "all",
		},
		{
			Durable:       "forge-jobs-worker",
			Service:       config.ServiceName("forge-worker"),
			Stream:        StreamForgeJobs,
			FilterSubject: SubjectForgeJobs,
			AckWait:       90 * time.Second,
			MaxDeliver:    5,
			DeliverPolicy: "all",
		},
	}
}

func StreamsForOwner(service config.ServiceName) []StreamSpec {
	streams := DomainStreams()
	switch service {
	case config.ServiceAccount:
		return []StreamSpec{streams[0]}
	case config.ServiceCommerce:
		return []StreamSpec{streams[1]}
	case config.ServicePayment:
		return []StreamSpec{streams[2]}
	case config.ServiceEntitlement:
		return []StreamSpec{streams[3]}
	case config.ServiceNailforge:
		return []StreamSpec{streams[4], streams[5]}
	default:
		return nil
	}
}

func ConsumersForService(service config.ServiceName) []ConsumerSpec {
	all := Consumers()
	var out []ConsumerSpec
	for _, consumer := range all {
		if consumer.Service == service {
			out = append(out, consumer)
		}
	}
	return out
}
