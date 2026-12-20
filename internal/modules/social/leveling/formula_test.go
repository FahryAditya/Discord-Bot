package leveling

import "testing"

func TestXPRequired(t *testing.T) {
	cases := []struct {
		level int64
		want  int64
	}{
		{0, 0},
		{1, 150},
		{2, 400},
		{3, 750},
		{5, 1750},
		{10, 6000},
		{20, 22000},
	}

	for _, tc := range cases {
		if got := XPRequired(tc.level); got != tc.want {
			t.Fatalf("level %d: expected %d, got %d", tc.level, tc.want, got)
		}
	}
}

func TestLevelFromXP_AndProgress(t *testing.T) {
	if lvl := LevelFromXP(0); lvl != 1 {
		t.Fatalf("expected level 1 at 0 XP, got %d", lvl)
	}
	if lvl := LevelFromXP(149); lvl != 1 {
		t.Fatalf("expected level 1 at 149 XP, got %d", lvl)
	}
	if lvl := LevelFromXP(150); lvl != 2 {
		t.Fatalf("expected level 2 at 150 XP, got %d", lvl)
	}

	// Sum of XPRequired(1..4) = 150 + 400 + 750 + 1200 = 2500 -> Level 5 with 0/1750 progress.
	if lvl := LevelFromXP(2500); lvl != 5 {
		t.Fatalf("expected level 5 at 2500 XP, got %d", lvl)
	}
	cur, req := Progress(2550)
	if cur != 50 || req != 1750 {
		t.Fatalf("expected progress (50, 1750) at 2550 XP, got (%d, %d)", cur, req)
	}
}
