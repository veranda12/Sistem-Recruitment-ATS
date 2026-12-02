package exam

import (
	"strings"
	"testing"
	"time"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

var qvA = uuid.MustParse("11111111-1111-1111-1111-111111111111")

func seedOf(b byte) []byte {
	s := make([]byte, 32)
	for i := range s {
		s[i] = b
	}
	return s
}

func TestKraepelinDigitsDeterministicAndValid(t *testing.T) {
	a := kraepelinDigits(seedOf(1), qvA, 1, 30)
	if a != kraepelinDigits(seedOf(1), qvA, 1, 30) {
		t.Fatal("seed dan kolom sama harus menghasilkan deret sama (penilaian ulang)")
	}
	if len(a) != 31 {
		t.Fatalf("panjang deret = %d, ingin rows+1 = 31", len(a))
	}
	for _, ch := range a {
		if ch < '1' || ch > '9' {
			t.Fatalf("angka di luar 1..9: %q dalam %s", ch, a)
		}
	}
	for _, rows := range []int{10, 33, 60} {
		if got := len(kraepelinDigits(seedOf(9), qvA, 7, rows)); got != rows+1 {
			t.Fatalf("rows %d: panjang %d", rows, got)
		}
	}
}

func TestKraepelinDigitsDifferPerParticipantColumnAndQuestion(t *testing.T) {
	base := kraepelinDigits(seedOf(1), qvA, 1, 40)
	if base == kraepelinDigits(seedOf(2), qvA, 1, 40) {
		t.Fatal("dua peserta (seed berbeda) mendapat deret sama")
	}
	if base == kraepelinDigits(seedOf(1), qvA, 2, 40) {
		t.Fatal("dua kolom mendapat deret sama")
	}
	if base == kraepelinDigits(seedOf(1), uuid.New(), 1, 40) {
		t.Fatal("dua soal (batch berbeda) mendapat deret sama")
	}
}

// Kesulitan setara: sebaran angka 1..9 rata. 9 x 2000 angka, tiap angka harus dalam +-15% dari harapan.
func TestKraepelinDigitsUniform(t *testing.T) {
	count := map[byte]int{}
	total := 0
	for i := 0; i < 600; i++ {
		d := kraepelinDigits(seedOf(byte(i)), qvA, i%50+1, 29)
		for j := 0; j < len(d); j++ {
			count[d[j]]++
			total++
		}
	}
	exp := float64(total) / 9
	for ch := byte('1'); ch <= '9'; ch++ {
		if f := float64(count[ch]); f < exp*0.85 || f > exp*1.15 {
			t.Fatalf("angka %c muncul %d kali, harapan sekitar %.0f", ch, count[ch], exp)
		}
	}
}

func TestKraepelinKey(t *testing.T) {
	if got := kraepelinKey("3572"); got != "829" {
		t.Fatalf("kunci 3572 = %s, ingin 829", got)
	}
	if got := kraepelinKey("99"); got != "8" {
		t.Fatalf("kunci 99 = %s, ingin 8", got)
	}
}

func TestValidKraepelinAnswer(t *testing.T) {
	for s, want := range map[string]bool{"": true, "0123456789": true, "12a": false, "1 2": false, "-1": false, strings.Repeat("1", 10): true, strings.Repeat("1", 11): false} {
		if got := validKraepelinAnswer(s, 10); got != want {
			t.Fatalf("validKraepelinAnswer(%q) = %v, ingin %v", s, got, want)
		}
	}
}

func TestKraepelinConfigValidateAndDuration(t *testing.T) {
	ok := KraepelinConfig{Columns: 40, Rows: 30, SecondsPerColumn: 15}
	if f := ok.Validate(); len(f) != 0 {
		t.Fatalf("konfigurasi valid ditolak: %v", f)
	}
	// 40 x 15 detik = 600 + 180 detik persiapan = 780 detik = 13 menit.
	if m := ok.MinDurationMinutes(); m != 13 {
		t.Fatalf("durasi minimal = %d, ingin 13", m)
	}
	bad := KraepelinConfig{Columns: 4, Rows: 61, SecondsPerColumn: 9}
	f := bad.Validate()
	for _, k := range []string{"columns", "rows", "secondsPerColumn"} {
		if f[k] == "" {
			t.Fatalf("batas %s tidak divalidasi: %v", k, f)
		}
	}
	if f := (KraepelinConfig{Columns: 60, Rows: 60, SecondsPerColumn: 60}).Validate(); len(f) != 0 {
		t.Fatalf("batas atas inklusif ditolak: %v", f)
	}
}

func at(sec int) *time.Time {
	t := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC).Add(time.Duration(sec) * time.Second)
	return &t
}

// keys/answers sederhana: kunci kolom = "0000..." sehingga jawaban "0" benar dan "1" salah.
func fixture(cfg KraepelinConfig, answered []int, wrong []int, savedAt func(c int) *time.Time) ([]string, []kraepelinAnswer) {
	keys := make([]string, cfg.Columns)
	ans := make([]kraepelinAnswer, cfg.Columns)
	for c := 0; c < cfg.Columns; c++ {
		keys[c] = strings.Repeat("0", cfg.Rows)
		d := strings.Repeat("0", answered[c]-wrong[c]) + strings.Repeat("1", wrong[c])
		ans[c] = kraepelinAnswer{Digits: d}
		if answered[c] > 0 && savedAt != nil {
			ans[c].SavedAt = savedAt(c)
		}
	}
	return keys, ans
}

func TestBuildKraepelinMetrics(t *testing.T) {
	cfg := KraepelinConfig{Columns: 4, Rows: 30, SecondsPerColumn: 15}
	keys, ans := fixture(cfg, []int{10, 12, 14, 16}, []int{1, 0, 2, 1}, func(c int) *time.Time { return at(15 * (c + 1)) })
	m := BuildKraepelin(cfg, keys, ans)
	if m.TotalAnswered != 52 || m.TotalWrong != 4 || m.TotalCorrect != 48 {
		t.Fatalf("total = %d/%d/%d", m.TotalAnswered, m.TotalCorrect, m.TotalWrong)
	}
	if m.Speed != 13 {
		t.Fatalf("kecepatan = %v, ingin 13", m.Speed)
	}
	if m.Accuracy != 92.31 { // 48/52
		t.Fatalf("ketelitian = %v, ingin 92.31", m.Accuracy)
	}
	if m.Stability != 6 || m.Highest != 16 || m.Lowest != 10 {
		t.Fatalf("keajegan = %d (%d-%d)", m.Stability, m.Highest, m.Lowest)
	}
	// Garis tren 10,12,14,16 tepat: kemiringan 2, intercept 8.
	if m.Endurance != 2 || m.TrendIntercept != 8 {
		t.Fatalf("ketahanan = %v intercept %v", m.Endurance, m.TrendIntercept)
	}
	if c := m.PerColumn[2]; c.Column != 3 || c.Answered != 14 || c.Correct != 12 || c.Wrong != 2 {
		t.Fatalf("kolom 3 = %+v", c)
	}
	if len(m.Flags) != 0 {
		t.Fatalf("pengerjaan wajar ditandai: %+v", m.Flags)
	}
}

func TestBuildKraepelinDecliningAndEmpty(t *testing.T) {
	cfg := KraepelinConfig{Columns: 5, Rows: 20, SecondsPerColumn: 10}
	keys, ans := fixture(cfg, []int{15, 13, 11, 9, 7}, []int{0, 0, 0, 0, 0}, nil)
	if m := BuildKraepelin(cfg, keys, ans); m.Endurance != -2 || m.Accuracy != 100 {
		t.Fatalf("kurva menurun: ketahanan %v ketelitian %v", m.Endurance, m.Accuracy)
	}
	// Tidak menjawab sama sekali: semua nol, tanpa pembagian dengan nol.
	m := BuildKraepelin(cfg, keys, make([]kraepelinAnswer, 5))
	if m.TotalAnswered != 0 || m.Accuracy != 0 || m.Speed != 0 || m.Stability != 0 || m.Endurance != 0 || len(m.PerColumn) != 5 {
		t.Fatalf("tanpa jawaban: %+v", m)
	}
}

// Jawaban lebih panjang dari kunci tidak membuat panic (validasi simpan sudah membatasi, ini lapis kedua).
func TestBuildKraepelinTolerantToLongAnswer(t *testing.T) {
	cfg := KraepelinConfig{Columns: 5, Rows: 10, SecondsPerColumn: 10}
	keys := []string{"0000000000", "", "", "", ""}
	ans := []kraepelinAnswer{{Digits: strings.Repeat("0", 12)}}
	if m := BuildKraepelin(cfg, keys, ans); m.PerColumn[0].Correct != 10 || m.PerColumn[0].Wrong != 2 {
		t.Fatalf("kolom 1 = %+v", m.PerColumn[0])
	}
}

func flagCodes(m KraepelinMetrics) map[string][]int {
	out := map[string][]int{}
	for _, f := range m.Flags {
		out[f.Code] = f.Columns
	}
	return out
}

func TestKraepelinFlags(t *testing.T) {
	cfg := KraepelinConfig{Columns: 5, Rows: 60, SecondsPerColumn: 10} // batas wajar 40 jawaban per kolom
	normal := func(c int) *time.Time { return at(10 * (c + 1)) }

	keys, ans := fixture(cfg, []int{20, 41, 20, 60, 20}, []int{0, 0, 0, 0, 0}, normal)
	if f := flagCodes(BuildKraepelin(cfg, keys, ans)); len(f["speed_implausible"]) != 2 || f["speed_implausible"][0] != 2 || f["speed_implausible"][1] != 4 {
		t.Fatalf("kecepatan tidak wajar: %v", f)
	}

	// Kolom 2 diterima 20 detik setelah kolom 3: dikerjakan ulang.
	keys, ans = fixture(cfg, []int{20, 20, 20, 20, 20}, []int{0, 0, 0, 0, 0}, func(c int) *time.Time {
		if c == 1 {
			return at(50)
		}
		return normal(c)
	})
	if f := flagCodes(BuildKraepelin(cfg, keys, ans)); len(f["column_revisited"]) != 1 || f["column_revisited"][0] != 2 {
		t.Fatalf("kolom diulang: %v", f)
	}

	// Rentang simpan kolom 1..5 = 200 detik, harapan 40 detik + toleransi 25 detik.
	keys, ans = fixture(cfg, []int{20, 20, 20, 20, 20}, []int{0, 0, 0, 0, 0}, func(c int) *time.Time { return at(50 * (c + 1)) })
	if _, ok := flagCodes(BuildKraepelin(cfg, keys, ans))["duration_exceeded"]; !ok {
		t.Fatal("durasi melebihi tidak ditandai")
	}

	// Offline: semua kolom terkirim sekaligus pada waktu yang sama. Bukan pola curang, tidak ditandai.
	keys, ans = fixture(cfg, []int{20, 20, 20, 20, 20}, []int{0, 0, 0, 0, 0}, func(int) *time.Time { return at(60) })
	if m := BuildKraepelin(cfg, keys, ans); len(m.Flags) != 0 {
		t.Fatalf("batch offline ditandai: %+v", m.Flags)
	}

	// Kolom kosong di tengah dilewati saat membandingkan urutan.
	keys, ans = fixture(cfg, []int{20, 0, 20, 20, 20}, []int{0, 0, 0, 0, 0}, normal)
	if m := BuildKraepelin(cfg, keys, ans); len(m.Flags) != 0 {
		t.Fatalf("kolom kosong menimbulkan tanda: %+v", m.Flags)
	}
}

func TestCheckKraepelinPackage(t *testing.T) {
	kv := sqlc.QuestionVersion{Kind: "kraepelin", Config: []byte(`{"columns":40,"rows":30,"secondsPerColumn":15}`)}
	mc := sqlc.QuestionVersion{Kind: "single"}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv, mc}, 60); f["questionVersionIds"] == "" {
		t.Fatalf("paket campuran harus ditolak: %v", f)
	}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv}, 12); f["durationMinutes"] == "" {
		t.Fatalf("durasi kurang harus ditolak: %v", f)
	}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv}, 13); f != nil {
		t.Fatalf("durasi pas ditolak: %v", f)
	}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{mc, {Kind: "essay"}}, 1); f != nil {
		t.Fatalf("paket biasa terpengaruh: %v", f)
	}
}

func TestReleasedFactsReviewOnly(t *testing.T) {
	_, _, facts, err := ReleasedFacts([]byte(`{"applicationId":"` + qvA.String() + `","assessmentKey":"kraepelin","score":null,"passed":null,"pendingManual":true,"reviewRequired":true}`))
	if err != nil || facts != nil {
		t.Fatalf("hasil tinjauan manusia tidak boleh menghasilkan fakta workflow: %v %v", facts, err)
	}
	_, _, facts, _ = ReleasedFacts([]byte(`{"applicationId":"` + qvA.String() + `","assessmentKey":"tes-dasar","score":80,"passed":true,"pendingManual":false}`))
	if facts["assessment.score"] != 80.0 || facts["assessment.passed"] != true {
		t.Fatalf("payload lama berubah: %v", facts)
	}
}
