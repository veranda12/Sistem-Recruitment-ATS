package exam

import (
	"fmt"
	"strings"
	"testing"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

func qvGroup(kind, group string) sqlc.QuestionVersion {
	cfg := []byte(`{}`)
	if group != "" {
		cfg = []byte(fmt.Sprintf(`{"group":%q}`, group))
	}
	return sqlc.QuestionVersion{ID: uuid.New(), Kind: kind, Config: cfg}
}

func pool(groups map[string]int) []sqlc.QuestionVersion {
	var out []sqlc.QuestionVersion
	for g, n := range groups {
		for i := 0; i < n; i++ {
			out = append(out, qvGroup("single", g))
		}
	}
	return out
}

func TestValidateDraw(t *testing.T) {
	p := pool(map[string]int{"Logika-mudah": 6, "Logika-sedang": 4})
	if msg := validateDraw([]DrawRule{{"Logika-mudah", 3}, {"Logika-sedang", 4}}, p); msg != "" {
		t.Fatalf("aturan valid ditolak: %s", msg)
	}
	for want, rules := range map[string][]DrawRule{
		"minimal satu aturan": nil,
		"lebih dari sekali":   {{"Logika-mudah", 1}, {"Logika-mudah", 1}},
		"minimal 1":           {{"Logika-mudah", 0}},
		"kurang dari 5":       {{"Logika-sedang", 5}},
		"hanya punya 0":       {{"Tidak-ada", 1}},
		"tidak valid":         {{"-awal", 1}},
	} {
		if msg := validateDraw(rules, p); !strings.Contains(msg, want) {
			t.Fatalf("aturan %v: pesan %q tidak memuat %q", rules, msg, want)
		}
	}
	if msg := validateDraw([]DrawRule{{"Logika-mudah", 1}}, append(p, qvGroup("kraepelin", ""))); !strings.Contains(msg, "Kraepelin") {
		t.Fatalf("soal terbangkit harus ditolak: %q", msg)
	}
	big := pool(map[string]int{"A": 201})
	if msg := validateDraw([]DrawRule{{"A", 201}}, big); !strings.Contains(msg, "maksimal 200") {
		t.Fatalf("total > 200: %q", msg)
	}
}

func TestDrawQuestionsPerParticipant(t *testing.T) {
	p := pool(map[string]int{"Mudah": 10, "Sedang": 10, "Sulit": 10})
	group := map[uuid.UUID]string{}
	for _, v := range p {
		group[v.ID] = questionGroup(v.Config)
	}
	rules := []DrawRule{{"Mudah", 3}, {"Sedang", 2}, {"Sulit", 1}}
	a1, err := drawQuestions(seedOf(1), rules, p)
	if err != nil || len(a1) != 6 {
		t.Fatalf("ambil: %v %d", err, len(a1))
	}
	// Komposisi kelompok sama untuk setiap peserta (kesulitan setara) dan tanpa duplikat.
	count := map[string]int{}
	seen := map[uuid.UUID]bool{}
	for _, id := range a1 {
		count[group[id]]++
		if seen[id] {
			t.Fatal("soal terambil dua kali")
		}
		seen[id] = true
	}
	if count["Mudah"] != 3 || count["Sedang"] != 2 || count["Sulit"] != 1 {
		t.Fatalf("komposisi: %v", count)
	}
	// Deterministik untuk seed sama (urutan kumpulan dari basis data tidak berpengaruh); berbeda antarpeserta.
	rev := append([]sqlc.QuestionVersion(nil), p...)
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	again, _ := drawQuestions(seedOf(1), rules, rev)
	for i := range a1 {
		if a1[i] != again[i] {
			t.Fatal("hasil ambil bergantung urutan kumpulan soal")
		}
	}
	different := false
	for s := byte(2); s < 10 && !different; s++ {
		b, _ := drawQuestions(seedOf(s), rules, p)
		for i := range a1 {
			different = different || a1[i] != b[i]
		}
	}
	if !different {
		t.Fatal("semua peserta mendapat sampel yang sama")
	}
}

func TestParseImportGroup(t *testing.T) {
	rows, _, err := ParseImport("jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan;kelompok\n" +
		"tunggal;2+2?;3|4;B;1;;;;Logika-mudah\n" +
		"sikap;Saya tepat waktu;STS|SS;1|5;1;;Disiplin;;Sikap-A\n" +
		"tunggal;Kelompok aneh;A|B;A;1;;;;<x>\n" +
		"tunggal;Tanpa kelompok;A|B;A;1\n")
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Group != "Logika-mudah" || len(rows[0].Errors) != 0 || rows[1].Group != "Sikap-A" || len(rows[2].Errors) == 0 || rows[3].Group != "" {
		t.Fatalf("kelompok: %+v", rows)
	}
	if _, _, cfg := optionPayload(rows[0]); questionGroup(cfg) != "Logika-mudah" {
		t.Fatalf("config kelompok: %s", cfg)
	}
	if _, _, cfg := optionPayload(rows[1]); questionGroup(cfg) != "Sikap-A" || !strings.Contains(string(cfg), `"points"`) {
		t.Fatalf("config sikap + kelompok: %s", cfg)
	}
	if _, _, cfg := optionPayload(rows[3]); cfg != nil {
		t.Fatalf("tanpa kelompok harus tanpa config: %s", cfg)
	}
}

func f64(v float64) *float64 { return &v }

func TestValidateComponents(t *testing.T) {
	ok := []BatteryComponent{{"kraepelin", 30, 60}, {"logika", 70, 50}}
	if msg := validateComponents(ok); msg != "" {
		t.Fatalf("valid ditolak: %s", msg)
	}
	for want, cs := range map[string][]BatteryComponent{
		"1 sampai 10":   nil,
		"paket berbeda": {{"a", 1, 0}, {"a", 1, 0}},
		"Bobot":         {{"a", 0, 0}},
		"Cut-off":       {{"a", 1, 101}},
	} {
		if msg := validateComponents(cs); !strings.Contains(msg, want) {
			t.Fatalf("%v: %q tidak memuat %q", cs, msg, want)
		}
	}
}

func TestScoreBattery(t *testing.T) {
	cs := []BatteryComponent{{"kraepelin", 1, 60}, {"ketelitian", 2, 50}, {"logika", 1, 0}}
	latest := map[string]sqlc.ApplicationReleasedResultsRow{
		"kraepelin":  {PackageKey: "kraepelin", ReviewRequired: true, ManualScore: f64(80)},
		"ketelitian": {PackageKey: "ketelitian", Score: f64(70)},
		"logika":     {PackageKey: "logika", Score: f64(55.5)},
	}
	// (80 x 1 + 70 x 2 + 55,5 x 1) / 4 = 68,88 (dibulatkan 2 desimal).
	score, passed, detail, ok := ScoreBattery(cs, 65, latest)
	if !ok || score != 68.88 || !passed || len(detail) != 3 || detail[0].Source != "tinjauan" || detail[1].Source != "otomatis" {
		t.Fatalf("battery: %v %v %v %+v", ok, score, passed, detail)
	}
	if _, p, _, _ := ScoreBattery(cs, 70, latest); p {
		t.Fatal("skor di bawah ambang harus tidak lulus")
	}
	// Satu subtes di bawah cut-off menggugurkan walau skor gabungan tinggi.
	latest["ketelitian"] = sqlc.ApplicationReleasedResultsRow{PackageKey: "ketelitian", Score: f64(45)}
	if s, p, d, ok := ScoreBattery(cs, 0, latest); !ok || p || d[1].Passed || s != 56.38 {
		t.Fatalf("gugur cut-off: %v %v %v", s, p, d[1])
	}
	// Belum lengkap: hasil wajib ditinjau tanpa nilai tinjauan, skor kosong (esai belum dinilai), atau subtes belum ada.
	for name, mutate := range map[string]func(m map[string]sqlc.ApplicationReleasedResultsRow){
		"tanpa nilai tinjauan": func(m map[string]sqlc.ApplicationReleasedResultsRow) {
			m["kraepelin"] = sqlc.ApplicationReleasedResultsRow{PackageKey: "kraepelin", ReviewRequired: true}
		},
		"skor kosong": func(m map[string]sqlc.ApplicationReleasedResultsRow) {
			m["logika"] = sqlc.ApplicationReleasedResultsRow{PackageKey: "logika"}
		},
		"subtes hilang": func(m map[string]sqlc.ApplicationReleasedResultsRow) { delete(m, "logika") },
	} {
		m := map[string]sqlc.ApplicationReleasedResultsRow{}
		for k, v := range latest {
			m[k] = v
		}
		mutate(m)
		if _, _, _, ok := ScoreBattery(cs, 0, m); ok {
			t.Fatalf("%s: battery dihitung padahal belum lengkap", name)
		}
	}
}
