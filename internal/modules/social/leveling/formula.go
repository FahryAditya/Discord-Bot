package leveling

// XPRequired returns the incremental XP needed to advance from currentLevel to currentLevel+1.
// Formula: 100*L + 50*L^2.
func XPRequired(currentLevel int64) int64 {
	if currentLevel < 1 {
		return 0
	}
	return 100*currentLevel + 50*currentLevel*currentLevel
}

// LevelFromXP calculates the current level from cumulative totalXP.
func LevelFromXP(totalXP int64) int64 {
	if totalXP <= 0 {
		return 1
	}

	level := int64(1)
	remaining := totalXP
	for {
		req := XPRequired(level)
		if remaining < req {
			break
		}
		remaining -= req
		level++
	}
	return level
}

// Progress returns XP earned within the current level and the XP required to reach the next level.
func Progress(totalXP int64) (current int64, required int64) {
	level := LevelFromXP(totalXP)
	remaining := totalXP
	if remaining < 0 {
		remaining = 0
	}
	for i := int64(1); i < level; i++ {
		remaining -= XPRequired(i)
	}
	return remaining, XPRequired(level)
}
