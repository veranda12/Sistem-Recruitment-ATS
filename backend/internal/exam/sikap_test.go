package exam

import (
	"encoding/json"
	"strings"
	"testing"

	"ats/db/sqlc"
)

func sk(dim, pair string, points []int, idx int) sikapResponse {
	return sikapResponse{Config: SikapConfig{Dimension: dim, Points: points, Pair: pair}, Index: idx}
}

var likert = []int{1, 2, 3, 4, 5}
var likertRev = []int{5, 4, 3, 2, 1}

func TestValidateSikap(t *testing.T) {
	if e := validateSikap(SikapConfig{Dimension: "Disiplin", Points: likert, Pair: "D-1"}, 5); len(e) != 0 {
		t.Fatalf("konfigurasi valid ditolak: %v", e)
	}
	cases := map[string]struct {
		cfg  SikapConfig
		opts int
		want string
	}{
		"poin kurang":   {SikapConfig{Dimension: "D", Points: []int{1, 2}}, 3, "Jumlah poin"},
		"poin negatif":  {SikapConfig{Dimension: "D", Points: []int{-1, 2}}, 2, "Poin tiap pilihan"},
		"poin > 10":     {SikapConfig{Dimension: "D", Points: []int{1, 11}}, 2, "Poin tiap pilihan"},
		"semua nol":     {SikapConfig{Dimension: "D", Points: []int{0, 0}}, 2, "Minimal satu"},
		"tanpa dimensi": {SikapConfig{Points: likert}, 5, "Dimensi wajib"},
		"pasangan aneh": {SikapConfig{Dimension: "D", Points: likert, Pair: "a b"}, 5, "Kode pasangan"},
		"opsi 1":        {SikapConfig{Dimension: "D", Points: []int{1}}, 1, "2 sampai 7"},
		"opsi 8":        {SikapConfig{Dimension: "D", Points: []int{1, 2, 3, 4, 5, 6, 7, 8}}, 8, "2 sampai 7"},
	}
	for name, c := range cases {
		if e := strings.Join(validateSikap(c.cfg, c.opts), " "); !strings.Contains(e, c.want) {
			t.Fatalf("%s: galat %q tidak memuat %q", name, e, c.want)
		}
	}
}

func TestParseImportSikap(t *testing.T) {
	csv := "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan\n" +
		"sikap;Saya datang tepat waktu;STS|TS|N|S|SS;1|2|3|4|5;1;;Disiplin;D1\n" +
		"likert;Saya sering terlambat;STS|TS|N|S|SS;5|4|3|2|1;1;;Disiplin;D1\n" +
		"sjt;Rekan tidak memakai APD. Apa yang Anda lakukan?;Diam saja|Tegur baik-baik|Lapor atasan|Ikut tidak memakai;1|4|3|0;2;;K3;\n" +
		"sikap;Tanpa dimensi;A|B;1|2;1;;;\n" +
		"sikap;Poin bukan angka;A|B;x|2;1;;D;\n" +
		"sikap;Poin kurang;A|B|C;1|2;1;;D;\n" +
		"tunggal;Soal biasa;A|B;A;1;;;\n"
	rows, _, err := ParseImport(csv)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 7 {
		t.Fatalf("baris %d", len(rows))
	}
	for i := 0; i < 3; i++ {
		if rows[i].Kind != "sikap" || len(rows[i].Errors) != 0 {
			t.Fatalf("baris %d harus valid: %+v", i+2, rows[i])
		}
	}
	if rows[0].Dimension != "Disiplin" || rows[0].Pair != "D1" || len(rows[0].Points) != 5 || rows[2].Points[3] != 0 || rows[2].Weight != 2 {
		t.Fatalf("isi baris sikap salah: %+v %+v", rows[0], rows[2])
	}
	for i, want := range map[int]string{3: "Dimensi wajib", 4: "bilangan bulat", 5: "Jumlah poin"} {
		if !strings.Contains(strings.Join(rows[i].Errors, " "), want) {
			t.Fatalf("baris %d: %v (ingin %q)", i+2, rows[i].Errors, want)
		}
	}
	if len(rows[6].Errors) != 0 || rows[6].Points != nil {
		t.Fatalf("soal biasa terpengaruh: %+v", rows[6])
	}
	// optionPayload: config hanya untuk sikap, poin sejajar urutan opsi a..e.
	_, _, cfg := optionPayload(rows[1])
	var c SikapConfig
	if err := json.Unmarshal(cfg, &c); err != nil || c.Points[0] != 5 || c.Dimension != "Disiplin" {
		t.Fatalf("config sikap: %s %v", cfg, err)
	}
	if _, _, cfg := optionPayload(rows[6]); cfg != nil {
		t.Fatalf("soal biasa tidak boleh punya config: %s", cfg)
	}
}

func TestBuildSikapDimensionsAndConsistency(t *testing.T) {
	rs := []sikapResponse{
		sk("Disiplin", "D1", likert, 4),    // SS = 5/5 = 100%
		sk("Disiplin", "D1", likertRev, 0), // butir terbalik, STS = 5/5 = 100% (konsisten)
		sk("Disiplin", "", likert, 2),      // N = 60%
		sk("K3", "K1", []int{1, 4, 3, 0}, 1),
		sk("K3", "K1", []int{1, 4, 3, 0}, 2), // 100% vs 75%: selisih 25
		sk("K3", "", []int{1, 4, 3, 0}, -1),  // tidak dijawab
	}
	m := BuildSikap(rs)
	if m.Kind != "sikap" || m.Items != 6 || m.Answered != 5 {
		t.Fatalf("hitungan: %+v", m)
	}
	// Disiplin (100 + 100 + 60) / 3 = 86,67; K3 (100 + 75) / 2 = 87,5. Urut nama.
	if len(m.Dimensions) != 2 || m.Dimensions[0].Name != "Disiplin" || m.Dimensions[0].Score != 86.67 || m.Dimensions[1].Score != 87.5 || m.Dimensions[1].Items != 3 || m.Dimensions[1].Answered != 2 {
		t.Fatalf("dimensi: %+v", m.Dimensions)
	}
	// Selisih pasangan D1 = 0, K1 = 25: konsistensi 100 - 12,5 = 87,5.
	if m.Pairs != 2 || m.Consistency == nil || *m.Consistency != 87.5 || len(m.Flags) != 0 {
		t.Fatalf("konsistensi: %d %v %+v", m.Pairs, m.Consistency, m.Flags)
	}
}

func TestBuildSikapFlags(t *testing.T) {
	// Dua pasangan saling bertentangan penuh: porsi 100% vs 20% (poin minimal Likert 1/5), selisih 80, konsistensi 20.
	inc := BuildSikap([]sikapResponse{
		sk("D", "P1", likert, 4), sk("D", "P1", likertRev, 4),
		sk("D", "P2", likert, 0), sk("D", "P2", likertRev, 0),
	})
	if inc.Consistency == nil || *inc.Consistency != 20 || len(inc.Flags) != 1 || inc.Flags[0].Code != "inconsistent" {
		t.Fatalf("tidak konsisten: %v %+v", inc.Consistency, inc.Flags)
	}
	// Satu pasangan saja tidak cukup untuk menandai.
	if one := BuildSikap([]sikapResponse{sk("D", "P1", likert, 4), sk("D", "P1", likertRev, 4)}); len(one.Flags) != 0 {
		t.Fatalf("satu pasangan ditandai: %+v", one.Flags)
	}
	// Pasangan yang salah satu butirnya kosong tidak dihitung.
	if half := BuildSikap([]sikapResponse{sk("D", "P1", likert, 4), sk("D", "P1", likertRev, -1)}); half.Pairs != 0 || half.Consistency != nil {
		t.Fatalf("pasangan tidak lengkap dihitung: %+v", half)
	}
	// 10 butir semua posisi pertama: pola seragam.
	var rs []sikapResponse
	for i := 0; i < 10; i++ {
		rs = append(rs, sk("D", "", likert, 0))
	}
	if u := BuildSikap(rs); len(u.Flags) != 1 || u.Flags[0].Code != "uniform_pattern" {
		t.Fatalf("pola seragam: %+v", u.Flags)
	}
	// 9 butir seragam: belum cukup butir.
	if u := BuildSikap(rs[:9]); len(u.Flags) != 0 {
		t.Fatalf("9 butir ditandai: %+v", u.Flags)
	}
}

func TestSikapOfMapsOpaqueOption(t *testing.T) {
	it := sqlc.ListAttemptItemsRow{Kind: "sikap", Config: []byte(`{"dimension":"D","points":[1,2,3,4,5]}`)}
	omap := map[string]string{"x1": "a", "x4": "d"}
	if r := sikapOf(it, omap, Value{Selected: []string{"x4"}}); r.Index != 3 {
		t.Fatalf("indeks = %d, ingin 3 (opsi d)", r.Index)
	}
	if s, ok := sikapOf(it, omap, Value{Selected: []string{"x4"}}).share(); !ok || s != 0.8 {
		t.Fatalf("porsi = %v", s)
	}
	for _, v := range []Value{{}, {Selected: []string{"x1", "x4"}}, {Selected: []string{"asing"}}} {
		if _, ok := sikapOf(it, omap, v).share(); ok {
			t.Fatalf("jawaban tidak sah dinilai: %+v", v)
		}
	}
}
