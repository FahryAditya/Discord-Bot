package leveling

import "testing"

func TestIsValidMessage(t *testing.T) {
	if IsValidMessage("") || IsValidMessage("   hi ") {
		t.Fatalf("expected short/empty messages to be invalid for XP")
	}
	if !IsValidMessage("halo semua!") {
		t.Fatalf("expected normal message to be valid for XP")
	}
}
