package database

import "testing"

func TestNormalizeDSN(t *testing.T) {
	supabase := "postgresql://user:pass@aws-1-ap-northeast-1.pooler.supabase.com:6543/postgres?pgbouncer=true"
	gotSupa := NormalizeDSN(supabase)
	wantSupa := "postgresql://user:pass@aws-1-ap-northeast-1.pooler.supabase.com:6543/postgres?sslmode=require"
	if gotSupa != wantSupa {
		t.Fatalf("supabase normalize:\nwant: %s\ngot:  %s", wantSupa, gotSupa)
	}

	neon := "postgresql://user:pass@ep-wispy-pine-pooler.us-east-1.aws.neon.tech/neondb?channel_binding=require&sslmode=require"
	gotNeon := NormalizeDSN(neon)
	wantNeon := "postgresql://user:pass@ep-wispy-pine-pooler.us-east-1.aws.neon.tech/neondb?sslmode=require"
	if gotNeon != wantNeon {
		t.Fatalf("neon normalize:\nwant: %s\ngot:  %s", wantNeon, gotNeon)
	}
}
