package sageretention

import "testing"

func TestPurgeOptionsDefaults(t *testing.T) {
	opts := PurgeOptions{}
	if opts.DryRun {
		t.Fatal("expected dry run false by default")
	}
}
