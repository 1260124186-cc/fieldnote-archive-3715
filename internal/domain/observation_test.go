package domain

import (
	"testing"
	"time"
)

func TestObservationValidation(t *testing.T) {
	o := Observation{Site: " Ridge ", Species: " Sparrow ", ObservedAt: time.Now(), Count: 2}
	n := o.Normalized()
	if n.Site != "ridge" || n.Species != "sparrow" {
		t.Fatal(n)
	}
	if err := n.Validate(); err != nil {
		t.Fatal(err)
	}
}
