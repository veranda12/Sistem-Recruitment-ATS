package exam

import (
	"strings"
	"testing"
	"time"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

func marksOf(keys []bool) string {
	var b strings.Builder
	for _, same := range keys {
		if same {
			b.WriteByte('S')
		} else {
			b.WriteByte('B')
		}
	}
	return b.String()
}

func TestKetelitianPairsDeterministicAndOneCharDiff(t *testing.T) {
	a := ketelitianPairs(seedOf(1), qvA, 1, 10)
	b := ketelitianPairs(seedOf(1), qvA, 1, 10)
	if len(a) != 10 {
		t.Fatalf("jumlah pasangan %d", len(a))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("seed dan halaman sama harus menghasilkan pasangan sama (penilaian ulang)")
		}
	}
	same, diff := 0, 0
	for page := 1; page <= 40; page++ {
		for _, p := range ketelitianPairs(seedOf(byte(page)), qvA, page, 10) {
			if len(p.Left) != len(p.Right) || len(p.Left) < 6 {
				t.Fatalf("panjang pasangan tidak wajar: %q %q", p.Left, p.Right)
			}
			n := 0
			for i := 0; i < len(p.Left); i++ {
				if p.Left[i] != p.Right[i] {
					n++
					if p.Left[i] == '-' || p.Right[i] == '-' {
						t.Fatalf("tanda hubung diubah: %q %q", p.Left, p.Right)
					}
				}
			}
			if p.Same && n != 0 {
				t.Fatalf("pasangan SAMA berbeda: %q %q", p.Left, p.Right)
			}
			if !p.Same && n != 1 {
				t.Fatalf("pasangan BEDA harus berbeda tepat satu karakter: %q %q (%d)", p.Left, p.Right, n)
			}
			if strings.ContainsAny(p.Left+p.Right, "IOQ") {
				t.Fatalf("huruf rancu I/O/Q dipakai: %q %q", p.Left, p.Right)
			}
			if p.Same {
				same++
			} else {
				diff++
			}
		}
	}
	// 400 pasangan: proporsi SAMA sekitar separuh (35-65%).
	if same < 140 || same > 260 {
		t.Fatalf("proporsi SAMA %d dari %d tidak seimbang", same, same+diff)
	}
}

func TestKetelitianPairsDifferPerParticipantAndPage(t *testing.T) {
	join := func(ps []KetelitianPair) string {
		var s []string
		for _, p := range ps {
			s = append(s, p.Left+"|"+p.Right)
		}
		return strings.Join(s, ",")
	}
	base := join(ketelitianPairs(seedOf(1), qvA, 1, 10))
	if base == join(ketelitianPairs(seedOf(2), qvA, 1, 10)) {
		t.Fatal("dua peserta mendapat halaman sama")
	}
	if base == join(ketelitianPairs(seedOf(1), qvA, 2, 10)) {
		t.Fatal("dua halaman sama")
	}
	if base == join(ketelitianPairs(seedOf(1), uuid.New(), 1, 10)) {
		t.Fatal("dua soal sama")
	}
}

func TestKetelitianConfigPagesAndDuration(t *testing.T) {
	c := KetelitianConfig{Pairs: 95, Seconds: 300}
	if c.Pages() != 10 || c.pageSize(10) != 5 || c.pageSize(1) != 10 {
		t.Fatalf("halaman %d, terakhir %d", c.Pages(), c.pageSize(10))
	}
	// 300 + 180 detik = 8 menit.
	if c.MinDurationMinutes() != 8 {
		t.Fatalf("durasi minimal %d", c.MinDurationMinutes())
	}
	f := (KetelitianConfig{Pairs: 19, Seconds: 1801}).Validate()
	if f["pairs"] == "" || f["seconds"] == "" {
		t.Fatalf("batas tidak divalidasi: %v", f)
	}
	if f := (KetelitianConfig{Pairs: 200, Seconds: 60}).Validate(); len(f) != 0 {
		t.Fatalf("batas inklusif ditolak: %v", f)
	}
}

func TestValidKetelitianMarks(t *testing.T) {
	for s, want := range map[string]bool{"": true, "SB-S": true, "SBSBSBSBSB": true, "SBSBSBSBSBS": false, "sb": false, "SX": false, "1": false} {
		if got := validKetelitianMarks(s, 10); got != want {
			t.Fatalf("validKetelitianMarks(%q) = %v", s, got)
		}
	}
}

func TestBuildKetelitianScoreAndFlags(t *testing.T) {
	cfg := KetelitianConfig{Pairs: 25, Seconds: 120}
	keys := [][]bool{
		{true, false, true, false, true, false, true, false, true, false},
		{true, true, true, true, true, false, false, false, false, false},
		{true, false, true, false, true},
	}
	t0 := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	at := func(s int) *time.Time { x := t0.Add(time.Duration(s) * time.Second); return &x }
	// Halaman 1 semua benar (10), halaman 2: 6 dijawab, 2 salah, 1 dilewati di tengah, halaman 3 kosong.
	ans := []ketelitianAnswer{
		{Marks: marksOf(keys[0]), SavedAt: at(40)},
		{Marks: "SSBB-BB", SavedAt: at(90)},
	}
	m := BuildKetelitian(cfg, keys, ans)
	if m.TotalAnswered != 16 || m.TotalCorrect != 14 || m.TotalWrong != 2 {
		t.Fatalf("total %d/%d/%d", m.TotalAnswered, m.TotalCorrect, m.TotalWrong)
	}
	// (14 - 2) / 25 = 48; ketelitian 14/16 = 87,5; 16 per 2 menit = 8.
	if m.Score != 48 || m.Accuracy != 87.5 || m.PerMinute != 8 {
		t.Fatalf("skor %v ketelitian %v per menit %v", m.Score, m.Accuracy, m.PerMinute)
	}
	if p := m.PerPage[1]; p.Answered != 6 || p.Wrong != 2 || p.Pairs != 10 || m.PerPage[2].Pairs != 5 || m.PerPage[2].SavedAt != nil {
		t.Fatalf("per halaman %+v %+v", p, m.PerPage[2])
	}
	if len(m.Flags) != 0 {
		t.Fatalf("pengerjaan wajar ditandai: %+v", m.Flags)
	}
	// Lebih banyak salah daripada benar: skor tidak negatif.
	if s := BuildKetelitian(cfg, keys, []ketelitianAnswer{{Marks: "BSBSBSBSBS"}}).Score; s != 0 {
		t.Fatalf("skor negatif harus 0, dapat %v", s)
	}
	// Tanpa jawaban: semua nol.
	if e := BuildKetelitian(cfg, keys, nil); e.TotalAnswered != 0 || e.Accuracy != 0 || e.Score != 0 || len(e.PerPage) != 3 {
		t.Fatalf("tanpa jawaban: %+v", e)
	}
	// 25 pasangan dalam 10 detik melebihi 1,5 per detik; rentang simpan 200 detik melebihi 10 + 30.
	fast := BuildKetelitian(KetelitianConfig{Pairs: 25, Seconds: 10}, keys, []ketelitianAnswer{
		{Marks: marksOf(keys[0]), SavedAt: at(0)}, {Marks: marksOf(keys[1]), SavedAt: at(100)}, {Marks: marksOf(keys[2]), SavedAt: at(200)}})
	codes := map[string]bool{}
	for _, f := range fast.Flags {
		codes[f.Code] = true
	}
	if !codes["speed_implausible"] || !codes["duration_exceeded"] {
		t.Fatalf("tanda tidak muncul: %+v", fast.Flags)
	}
}

func TestKetelitianKeysMatchPairs(t *testing.T) {
	cfg := KetelitianConfig{Pairs: 23, Seconds: 60}
	keys := ketelitianKeys(seedOf(7), qvA, cfg)
	if len(keys) != 3 || len(keys[2]) != 3 {
		t.Fatalf("bentuk kunci %d/%d", len(keys), len(keys[2]))
	}
	for p := range keys {
		for i, pr := range ketelitianPairs(seedOf(7), qvA, p+1, cfg.pageSize(p+1)) {
			if keys[p][i] != pr.Same {
				t.Fatal("kunci tidak sesuai pasangan yang dikirim")
			}
		}
	}
}

func TestCheckGeneratedPackageKetelitian(t *testing.T) {
	kv := sqlc.QuestionVersion{Kind: "ketelitian", Config: []byte(`{"pairs":100,"seconds":300}`)}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv, {Kind: "single"}}, 60); !strings.Contains(f["questionVersionIds"], "Ketelitian") {
		t.Fatalf("paket campuran: %v", f)
	}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv}, 7); !strings.Contains(f["durationMinutes"], "minimal 8 menit") {
		t.Fatalf("durasi kurang: %v", f)
	}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv}, 8); f != nil {
		t.Fatalf("durasi pas ditolak: %v", f)
	}
	kr := sqlc.QuestionVersion{Kind: "kraepelin", Config: []byte(`{"columns":5,"rows":10,"secondsPerColumn":10}`)}
	if f := checkGeneratedPackage([]sqlc.QuestionVersion{kv, kr}, 60); f["questionVersionIds"] == "" {
		t.Fatalf("Kraepelin + Ketelitian dalam satu paket harus ditolak: %v", f)
	}
}

func TestValueEmptyMarks(t *testing.T) {
	dash, sb := "---", "-S-"
	if !(&Value{Marks: &dash}).empty() || (&Value{Marks: &sb}).empty() {
		t.Fatal("tanda kosong '---' harus dianggap kosong, '-S-' tidak")
	}
}
