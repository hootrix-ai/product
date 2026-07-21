package sitecredit

import "testing"

func TestLinearMeterCredits(t *testing.T) {
	got := linearMeterCredits(17, 100, 1)
	if got != 0.17 {
		t.Fatalf("17 spans: got %v want 0.17", got)
	}
	got = linearMeterCredits(1, 100, 1)
	if got != 0.01 {
		t.Fatalf("1 span: got %v want 0.01", got)
	}
	got = linearMeterCredits(250, 100, 1)
	if got != 2.5 {
		t.Fatalf("250 spans: got %v want 2.5", got)
	}
}
