package main

import (
	"errors"
	"testing"
)

func TestDeliveryDecisionCapturesProcessingFailure(t *testing.T) {
	if got := deliveryDecision(errors.New("processing failed")); got != Captured {
		t.Fatalf("failure state = %q, want %q", got, Captured)
	}
	if got := deliveryDecision(nil); got != Delivered {
		t.Fatalf("success state = %q, want %q", got, Delivered)
	}
}
