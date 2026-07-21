package sitecredit

import "testing"

func TestCalculateAttachmentCredits(t *testing.T) {
	// 1 GB at 0.148 * 5 / 0.068 ≈ 10.882 credits
	got := CalculateAttachmentCredits(1073741824)
	if got < 10.8 || got > 11.0 {
		t.Fatalf("CalculateAttachmentCredits(1GB) = %v, want ~10.88", got)
	}
	if CalculateAttachmentCredits(0) != 0 {
		t.Fatal("zero bytes should be free")
	}
}
