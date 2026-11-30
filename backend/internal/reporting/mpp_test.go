package reporting

import (
	"testing"
	"time"
)

func TestFillStats(t *testing.T) {
	cases := []struct {
		headcount, hired, filled, gap int64
		pct                           float64
	}{
		{3, 2, 2, 1, 66.67}, // 2/3 = 66,666... -> 66,67
		{6, 1, 1, 5, 16.67}, // 1/6 = 16,666... -> 16,67
		{8, 1, 1, 7, 12.5},  // 1/8 = 12,5 tepat
		{3, 0, 0, 3, 0},
		{5, 5, 5, 0, 100},
		{3, 4, 3, 0, 100}, // hired melebihi headcount: gap 0, persen tidak di atas 100
		{200, 1, 1, 199, 0.5},
		{400, 1, 1, 399, 0.25},
		{800, 1, 1, 799, 0.13}, // 0,125 tepat setengah -> dibulatkan ke atas
	}
	for _, c := range cases {
		filled, gap, pct := fillStats(c.headcount, c.hired)
		if filled != c.filled || gap != c.gap || pct != c.pct {
			t.Fatalf("fillStats(%d, %d) = (%d, %d, %v), ingin (%d, %d, %v)", c.headcount, c.hired, filled, gap, pct, c.filled, c.gap, c.pct)
		}
	}
}

func TestDaysBetweenOrgZone(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		from, to string
		days     int
	}{
		{"2026-11-01T03:00:00Z", "2026-11-11T03:00:00Z", 10},
		// 23.30 WIB tanggal 1 -> 00.30 WIB tanggal 11 = 10 hari kalender walau baru 9 hari 1 jam.
		{"2026-11-01T16:30:00Z", "2026-11-10T17:30:00Z", 10},
		// Hari yang sama di WIB (2 Nov 01.00 dan 17.00) walau tanggal UTC berbeda (1 dan 2 Nov).
		{"2026-11-01T18:00:00Z", "2026-11-02T10:00:00Z", 0},
		// Tanggal UTC sama (1 Nov), tetapi di WIB sudah berganti hari (23.30 -> 01.00).
		{"2026-11-01T16:30:00Z", "2026-11-01T18:00:00Z", 1},
		{"2026-11-01T01:00:00Z", "2026-11-01T16:59:00Z", 0},
		{"2026-11-01T01:00:00Z", "2026-11-01T17:00:00Z", 1},
	}
	for _, c := range cases {
		if d := daysBetween(jkt, at(c.from), at(c.to)); d != c.days {
			t.Fatalf("daysBetween(%s, %s) = %d, ingin %d", c.from, c.to, d, c.days)
		}
	}
}
