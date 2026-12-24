package group

import "testing"

func TestToActivityTypeValue(t *testing.T) {
	cases := map[string]string{
		"Attack":       "ATTACK",
		"Runecraft":    "RUNECRAFT",
		"Construction": "CONSTRUCTION",

		"Hunter":  "HUNTER",
		"Sailing": "SAILING",
	}

	for name, expected := range cases {
		if got := toActivityTypeValue(name); got != expected {
			t.Fatalf("expected %q to map to %q, got %q", name, expected, got)
		}
	}
}

func TestToActivityTypeValueStripsPunctuationAndSpaces(t *testing.T) {
	if got := toActivityTypeValue("Chambers of Xeric: Challenge Mode"); got != "CHAMBERS_OF_XERIC_CHALLENGE_MODE" {
		t.Fatalf("unexpected mapping: %q", got)
	}
	if got := toActivityTypeValue("Phosani's Nightmare"); got != "PHOSANIS_NIGHTMARE" {
		t.Fatalf("unexpected mapping: %q", got)
	}
}
