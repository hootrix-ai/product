package siteretention

import "testing"

func TestEffectiveDays(t *testing.T) {
	d := 90
	if got := EffectiveDays(&d); got != 90 {
		t.Fatalf("EffectiveDays(90) = %d, want 90", got)
	}
	if got := EffectiveDays(nil); got != PolicyFromConfig().DefaultDays {
		t.Fatalf("EffectiveDays(nil) = %d, want default %d", got, PolicyFromConfig().DefaultDays)
	}
	if v, ok := ValidateUserDays(60); !ok || v != 60 {
		t.Fatalf("ValidateUserDays(60) = %d, %v", v, ok)
	}
}
