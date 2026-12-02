package exam

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

// Generator soal (pekerjaan 1-4, BRD K-08, UAT-39). Soal bank diberi kelompok (config.group, kolom CSV ke-9).
// Paket dapat menyatakan aturan ambil per kelompok; tiap peserta mendapat sampel berbeda dari seed-nya dengan
// komposisi kelompok (dan karenanya tingkat kesulitan) yang sama. Kunci tetap mengikuti soal asli.

var groupRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _-]{0,39}$`)

type DrawRule struct {
	Group string `json:"group"`
	Count int    `json:"count"`
}

// questionGroup membaca kelompok soal dari config (kosong bila tidak berkelompok).
func questionGroup(config []byte) string {
	var c struct {
		Group string `json:"group"`
	}
	_ = json.Unmarshal(config, &c)
	return c.Group
}

// validateDraw memeriksa aturan terhadap kumpulan soal paket: kelompok unik, jumlah 1..200 total, cukup soal per
// kelompok, dan tidak ada soal terbangkit (Kraepelin/Ketelitian berdiri sendiri).
func validateDraw(rules []DrawRule, qvs []sqlc.QuestionVersion) string {
	if len(rules) == 0 {
		return "Isi minimal satu aturan ambil."
	}
	pool := map[string]int{}
	for _, v := range qvs {
		if generatedKinds[v.Kind] != "" {
			return "Soal Kraepelin/Ketelitian tidak dapat diambil acak per kelompok."
		}
		pool[questionGroup(v.Config)]++
	}
	seen := map[string]bool{}
	total := 0
	for _, r := range rules {
		if !groupRe.MatchString(r.Group) {
			return "Nama kelompok tidak valid."
		}
		if seen[r.Group] {
			return fmt.Sprintf("Kelompok %s ditulis lebih dari sekali.", r.Group)
		}
		seen[r.Group] = true
		if r.Count < 1 {
			return fmt.Sprintf("Jumlah ambil kelompok %s minimal 1.", r.Group)
		}
		if pool[r.Group] < r.Count {
			return fmt.Sprintf("Kelompok %s hanya punya %d soal di paket, kurang dari %d.", r.Group, pool[r.Group], r.Count)
		}
		total += r.Count
	}
	if total > 200 {
		return "Total soal yang diambil maksimal 200."
	}
	return ""
}

// drawQuestions memilih soal per aturan secara deterministik dari seed (urutan kumpulan diurutkan menurut ID agar
// hasil tidak bergantung urutan basis data).
func drawQuestions(seed []byte, rules []DrawRule, qvs []sqlc.QuestionVersion) ([]uuid.UUID, error) {
	byGroup := map[string][]uuid.UUID{}
	for _, v := range qvs {
		g := questionGroup(v.Config)
		byGroup[g] = append(byGroup[g], v.ID)
	}
	var out []uuid.UUID
	for _, r := range rules {
		pool := byGroup[r.Group]
		if len(pool) < r.Count {
			return nil, fmt.Errorf("kelompok %s kurang soal (%d < %d)", r.Group, len(pool), r.Count)
		}
		sort.Slice(pool, func(i, j int) bool { return bytes.Compare(pool[i][:], pool[j][:]) < 0 })
		perm := permutation(seed, "draw:"+r.Group, len(pool))
		for _, i := range perm[:r.Count] {
			out = append(out, pool[i])
		}
	}
	return out, nil
}
