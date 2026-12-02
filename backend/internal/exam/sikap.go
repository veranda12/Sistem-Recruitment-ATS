package exam

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
)

// Sikap Kerja / SJT (BRD 5.2-5.4, UAT-38). Soal pilihan satu jawaban dengan poin per opsi:
// Likert (mis. 1-5, butir terbalik cukup ditulis poinnya terbalik) atau SJT (mis. paling tepat 4 sampai paling tidak tepat 1).
// Skor butir = poin opsi terpilih / poin maksimal x bobot, ikut skor paket biasa. Opsi tidak diacak (urutan bermakna).
// Tambahan untuk peninjau: skor per dimensi, indeks konsistensi dari pasangan butir, dan tanda pola jawaban.

const (
	maxSikapPoints = 10
	// Indeks konsistensi di bawah ambang ini (dengan minimal sikapMinPairs pasangan terjawab) membuat hasil wajib ditinjau.
	sikapConsistencyMin = 60
	sikapMinPairs       = 2
	// Pola seragam: minimal sikapUniformMin butir terjawab dan >= 90% memilih posisi opsi yang sama.
	sikapUniformMin   = 10
	sikapUniformShare = 0.9
)

var sikapPairRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,20}$`)

// SikapConfig disimpan di question_versions.config. Points sejajar dengan urutan opsi (a, b, c, ...).
type SikapConfig struct {
	Dimension string `json:"dimension"`
	Points    []int  `json:"points"`
	Pair      string `json:"pair,omitempty"`
	// Group: kelompok soal untuk generator (pekerjaan 1-4); kosong = tidak berkelompok.
	Group string `json:"group,omitempty"`
}

func (s SikapConfig) maxPoints() int {
	m := 0
	for _, p := range s.Points {
		m = max(m, p)
	}
	return m
}

// validateSikap memeriksa konfigurasi terhadap jumlah opsi; mengembalikan pesan galat (kosong = valid).
func validateSikap(s SikapConfig, options int) []string {
	var errs []string
	if options < 2 || options > 7 {
		errs = append(errs, "Soal sikap memiliki 2 sampai 7 pilihan.")
	}
	if len(s.Points) != options {
		errs = append(errs, "Jumlah poin harus sama dengan jumlah pilihan (dipisah |).")
	}
	for _, p := range s.Points {
		if p < 0 || p > maxSikapPoints {
			errs = append(errs, fmt.Sprintf("Poin tiap pilihan 0 sampai %d.", maxSikapPoints))
			break
		}
	}
	if len(s.Points) > 0 && s.maxPoints() == 0 {
		errs = append(errs, "Minimal satu pilihan berpoin lebih dari 0.")
	}
	if l := len([]rune(s.Dimension)); l < 1 || l > 60 {
		errs = append(errs, "Dimensi wajib diisi (maksimal 60 karakter), mis. Disiplin.")
	}
	if s.Pair != "" && !sikapPairRe.MatchString(s.Pair) {
		errs = append(errs, "Kode pasangan hanya huruf, angka, tanda hubung (maksimal 20).")
	}
	return errs
}

func parseSikapConfig(raw []byte) (SikapConfig, error) {
	var s SikapConfig
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if len(s.Points) == 0 || s.maxPoints() == 0 {
		return s, fmt.Errorf("konfigurasi sikap tidak valid: %s", raw)
	}
	return s, nil
}

// sikapResponse: satu butir sikap yang sudah dinilai. Index = posisi opsi asli (0 = a); -1 = tidak dijawab.
type sikapResponse struct {
	Config SikapConfig
	Index  int
}

func (r sikapResponse) share() (float64, bool) {
	if r.Index < 0 || r.Index >= len(r.Config.Points) {
		return 0, false
	}
	return float64(r.Config.Points[r.Index]) / float64(r.Config.maxPoints()), true
}

type SikapDimension struct {
	Name     string  `json:"name"`
	Items    int     `json:"items"`
	Answered int     `json:"answered"`
	Score    float64 `json:"score"`
}

type SikapMetrics struct {
	Kind        string           `json:"kind"`
	Items       int              `json:"items"`
	Answered    int              `json:"answered"`
	Dimensions  []SikapDimension `json:"dimensions"`
	Pairs       int              `json:"pairs"`
	Consistency *float64         `json:"consistency"`
	Flags       []KraepelinFlag  `json:"flags"`
}

// BuildSikap: skor dimensi = rata-rata persen poin butir terjawab di dimensi itu. Konsistensi = 100 - rata-rata selisih
// persen antarbutir dalam satu kode pasangan (pasangan dengan semua butir terjawab). Fungsi murni.
func BuildSikap(rs []sikapResponse) SikapMetrics {
	m := SikapMetrics{Kind: "sikap", Items: len(rs), Dimensions: []SikapDimension{}, Flags: []KraepelinFlag{}}
	dims := map[string]*SikapDimension{}
	sums := map[string]float64{}
	pairs := map[string][]float64{}
	pairSize := map[string]int{}
	positions := map[int]int{}
	for _, r := range rs {
		d := dims[r.Config.Dimension]
		if d == nil {
			d = &SikapDimension{Name: r.Config.Dimension}
			dims[r.Config.Dimension] = d
		}
		d.Items++
		if r.Config.Pair != "" {
			pairSize[r.Config.Pair]++
		}
		s, ok := r.share()
		if !ok {
			continue
		}
		m.Answered++
		d.Answered++
		sums[r.Config.Dimension] += s
		positions[r.Index]++
		if r.Config.Pair != "" {
			pairs[r.Config.Pair] = append(pairs[r.Config.Pair], s)
		}
	}
	for name, d := range dims {
		if d.Answered > 0 {
			d.Score = round2(sums[name] / float64(d.Answered) * 100)
		}
		m.Dimensions = append(m.Dimensions, *d)
	}
	sort.Slice(m.Dimensions, func(i, j int) bool { return m.Dimensions[i].Name < m.Dimensions[j].Name })

	var diffs []float64
	for code, ss := range pairs {
		if len(ss) < 2 || len(ss) != pairSize[code] {
			continue
		}
		lo, hi := ss[0], ss[0]
		for _, s := range ss {
			lo, hi = math.Min(lo, s), math.Max(hi, s)
		}
		diffs = append(diffs, hi-lo)
	}
	m.Pairs = len(diffs)
	if len(diffs) > 0 {
		sum := 0.0
		for _, d := range diffs {
			sum += d
		}
		c := round2(100 - sum/float64(len(diffs))*100)
		m.Consistency = &c
		if len(diffs) >= sikapMinPairs && c < sikapConsistencyMin {
			m.Flags = append(m.Flags, KraepelinFlag{Code: "inconsistent",
				Message: fmt.Sprintf("Indeks konsistensi %.2f di bawah %d: jawaban pada pernyataan yang semakna saling bertentangan.", c, sikapConsistencyMin)})
		}
	}
	if m.Answered >= sikapUniformMin {
		for _, n := range positions {
			if float64(n) >= sikapUniformShare*float64(m.Answered) {
				m.Flags = append(m.Flags, KraepelinFlag{Code: "uniform_pattern",
					Message: fmt.Sprintf("%d dari %d jawaban memilih posisi pilihan yang sama: kemungkinan dijawab tanpa membaca.", n, m.Answered)})
				break
			}
		}
	}
	return m
}
