package recruitment

import (
	"fmt"
	"strings"
)

// Syarat pendidikan lowongan (BRD 3.3, 8.4). Kode minimum: SMA_SMK < D3 < S1_D4 < S2; D4 setara S1.
var minEducations = []string{"SMA_SMK", "D3", "S1_D4", "S2"}

var minEducationLabel = map[string]string{"SMA_SMK": "SMA/SMK", "D3": "D3", "S1_D4": "S1/D4", "S2": "S2"}

var minEducationRank = map[string]int{"SMA_SMK": 1, "D3": 2, "S1_D4": 3, "S2": 4}

// profileLevelRank memetakan jenjang profil (education.level) ke peringkat yang sama. Lainnya = 0: tidak memenuhi
// minimum apa pun. S3 di atas S2.
var profileLevelRank = map[string]int{"SMA": 1, "SMK": 1, "D3": 2, "D4": 3, "S1": 3, "S2": 4, "S3": 5}

// educationShortfall mengembalikan alasan bila riwayat pendidikan tidak memenuhi syarat, atau "" bila memenuhi.
// IPK diambil dari riwayat yang memenuhi jenjang minimum (nilai terbaik); tanpa IPK pada riwayat itu = tidak memenuhi.
func educationShortfall(minEdu *string, minGPA *float64, edu []educationDTO) string {
	if minEdu == nil {
		return ""
	}
	need := minEducationRank[*minEdu]
	highest, highestLevel := 0, ""
	var bestGPA *float64
	for _, e := range edu {
		r := profileLevelRank[e.Level]
		if r > highest {
			highest, highestLevel = r, e.Level
		}
		if r >= need && e.GPA != nil && (bestGPA == nil || *e.GPA > *bestGPA) {
			g := *e.GPA
			bestGPA = &g
		}
	}
	syarat := "pendidikan minimal " + minEducationLabel[*minEdu]
	if minGPA != nil {
		syarat += " dengan IPK minimal " + gpaText(*minGPA)
	}
	if highest < need {
		punya := "belum ada riwayat pendidikan yang diakui"
		if highestLevel != "" {
			punya = "pendidikan tertinggi di profil Anda " + highestLevel
		}
		return fmt.Sprintf("Lowongan ini mensyaratkan %s; %s.", syarat, punya)
	}
	if minGPA != nil && (bestGPA == nil || *bestGPA < *minGPA) {
		punya := "IPK belum diisi pada riwayat pendidikan yang memenuhi jenjang"
		if bestGPA != nil {
			punya = "IPK tertinggi di profil Anda " + gpaText(*bestGPA)
		}
		return fmt.Sprintf("Lowongan ini mensyaratkan %s; %s.", syarat, punya)
	}
	return ""
}

func gpaText(g float64) string { return strings.Replace(fmt.Sprintf("%.2f", g), ".", ",", 1) }
