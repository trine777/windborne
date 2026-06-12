package events

import "testing"

func TestSubjectFor(t *testing.T) {
	tests := []struct {
		owner string
		event string
		want  string
	}{
		{OwnerPayment, EventPaymentSettled, "payment.evt.payment_settled"},
		{OwnerCommerce, EventOrderFulfilled, "commerce.evt.order_fulfilled"},
		{OwnerAccount, EventCreditsReleased, "account.evt.credits_released"},
	}

	for _, tt := range tests {
		if got := SubjectFor(tt.owner, tt.event); got != tt.want {
			t.Fatalf("SubjectFor(%q, %q) = %q, want %q", tt.owner, tt.event, got, tt.want)
		}
	}
}
