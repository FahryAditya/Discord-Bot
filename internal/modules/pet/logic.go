package pet

import (
	"time"

	"discord-bot/internal/database/models"
)

// PetXPRequired returns the XP needed to level up a Rakun from level to level+1.
func PetXPRequired(level int) int64 {
	if level < 1 {
		level = 1
	}
	return int64(level) * 50
}

// StageName returns the evolution stage name of a Rakun based on level.
func StageName(level int) string {
	switch {
	case level >= 20:
		return "Celestial Rakun"
	case level >= 10:
		return "Shinobi Rakun"
	case level >= 5:
		return "Street Rakun"
	default:
		return "Baby Rakun"
	}
}

// MoodLabel summarizes the Rakun's current mood based on its stats.
func MoodLabel(hunger, happiness, energy int) string {
	avg := (hunger + happiness + energy) / 3
	switch {
	case avg >= 80:
		return "Sangat Senang"
	case avg >= 55:
		return "Ceria"
	case avg >= 30:
		return "Biasa Saja"
	case hunger < 25:
		return "Lapar"
	case energy < 25:
		return "Lelah"
	default:
		return "Murung"
	}
}

// ApplyDecay lazily updates hunger, happiness, and energy based on elapsed time since UpdatedAt.
func ApplyDecay(p *models.UserPet, now time.Time) {
	if p == nil || p.UpdatedAt.IsZero() {
		return
	}
	elapsed := now.Sub(p.UpdatedAt)
	if elapsed < time.Hour {
		return
	}
	hours := int(elapsed / time.Hour)
	if hours > 48 {
		hours = 48
	}

	p.Hunger = clampStat(p.Hunger - hours*5)
	p.Happiness = clampStat(p.Happiness - hours*3)
	p.Energy = clampStat(p.Energy + hours*10)
}

// AddPetXP adds XP and advances level if the threshold is reached. Returns true if leveled up.
func AddPetXP(p *models.UserPet, amount int64) bool {
	if amount <= 0 {
		return false
	}
	p.XP += amount
	leveledUp := false
	for p.XP >= PetXPRequired(p.Level) {
		p.XP -= PetXPRequired(p.Level)
		p.Level++
		leveledUp = true
	}
	return leveledUp
}

func clampStat(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
