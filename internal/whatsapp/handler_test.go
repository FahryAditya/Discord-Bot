package whatsapp

import (
	"strings"
	"testing"
	"time"
)

func TestPingText(t *testing.T) {
	b := &Bot{
		prefix:    "!",
		hasDB:     true,
		startedAt: time.Now().Add(-5 * time.Second),
	}

	got := b.pingText()
	if !strings.Contains(got, "Pong!") || !strings.Contains(got, "Terhubung (PostgreSQL)") || !strings.Contains(got, "!menu") {
		t.Fatalf("unexpected ping text: %q", got)
	}
}
