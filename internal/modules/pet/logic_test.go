package pet

import (
	"testing"
	"time"

	"discord-bot/internal/database/models"
)

func TestPetLogic(t *testing.T) {
	if StageName(1) != "Baby Rakun" || StageName(7) != "Street Rakun" || StageName(12) != "Shinobi Rakun" || StageName(25) != "Celestial Rakun" {
		t.Fatalf("unexpected evolution stage mapping")
	}

	p := &models.UserPet{
		Level:     1,
		XP:        0,
		Hunger:    80,
		Happiness: 80,
		Energy:    40,
		UpdatedAt: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
	}

	ApplyDecay(p, time.Date(2026, 12, 15, 13, 0, 0, 0, time.UTC))
	if p.Hunger != 65 || p.Happiness != 71 || p.Energy != 70 {
		t.Fatalf("unexpected decay stats: hunger=%d happiness=%d energy=%d", p.Hunger, p.Happiness, p.Energy)
	}

	if !AddPetXP(p, 55) || p.Level != 2 || p.XP != 5 {
		t.Fatalf("expected level up to 2 with 5 XP, got level=%d xp=%d", p.Level, p.XP)
	}
}
