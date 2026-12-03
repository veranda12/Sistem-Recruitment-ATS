package recruitment

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"github.com/google/uuid"

	"ats/db/sqlc"
	"ats/internal/platform"
	"ats/internal/workflow"
)

// Fakta rule workflow per lamaran (pekerjaan 2-8, BRD K-01). Data kandidat diambil dari snapshot profil saat melamar
// (immutable), bukan profil terkini: kandidat tidak dapat mengubah profil di tengah proses agar lolos syarat, dan hasilnya
// sama dengan pemeriksaan pendidikan minimum saat melamar. Lowongan dan histori dihitung saat perintah dijalankan.
// Data yang tidak ada (profil kosong, snapshot dianonimkan) tidak menjadi fakta: rule yang memakainya tidak terpenuhi.

// educationLevelByRank memetakan peringkat profileLevelRank ke kode fakta education.level.
var educationLevelByRank = map[int]string{1: "SMA_SMK", 2: "D3", 3: "S1_D4", 4: "S2", 5: "S3"}

// RuleFacts memenuhi workflow.FactLoader. Lamaran yang tidak ada menghasilkan fakta kosong (engine yang menjawab 404).
func RuleFacts(ctx context.Context, q *sqlc.Queries, applicationID uuid.UUID) (workflow.Facts, error) {
	src, err := q.GetApplicationRuleSource(ctx, applicationID)
	if platform.IsNoRows(err) {
		return workflow.Facts{}, nil
	}
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(src.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	f := workflow.Facts{"job.track": src.JobTrack}

	var snap struct {
		Profile *profileDTO `json:"profile"`
	}
	if len(src.Snapshot) > 0 {
		if err := json.Unmarshal(src.Snapshot, &snap); err != nil {
			snap.Profile = nil
		}
	}
	if p := snap.Profile; p != nil {
		profileFacts(f, p, src.MinEducation, src.MinGpa, now)
	}

	hf, err := loadHistoryFacts(ctx, q, src.OrgID, src.ID, src.CandidateUserID, src.JobTrack, now)
	if err != nil {
		return nil, err
	}
	h := evaluateHistory(hf, func(uuid.UUID, uuid.UUID) bool { return true })
	noShows := 0
	for _, r := range h.Reasons {
		if r.Rule == RuleNoShowUnconfirmed {
			noShows++
		}
	}
	// Hasil MCU adalah data kesehatan: hanya status kelayakan, tanpa diagnosis; nilainya tidak masuk bukti transisi.
	fit, err := q.LatestValidMcuFitStatus(ctx, src.ID)
	if err == nil {
		f["mcu.fit_status"] = fit
	} else if !platform.IsNoRows(err) {
		return nil, err
	}
	f["history.category"] = h.Category
	f["history.former_employee"] = hf.Former != nil
	f["history.no_show_count"] = float64(noShows)
	return f, nil
}

// profileFacts mengisi fakta dari snapshot profil. now sudah di zona waktu organisasi.
func profileFacts(f workflow.Facts, p *profileDTO, minEdu *string, minGPA *float64, now time.Time) {
	if p.BirthDate != nil {
		if bd, err := time.Parse("2006-01-02", *p.BirthDate); err == nil {
			f["candidate.age"] = float64(ageOn(bd, now))
		}
	}
	if workflow.NormalizeText(p.City) != "" {
		f["candidate.city"] = p.City
	}
	if m, ok := experienceMonths(p.Experiences, now); ok {
		f["candidate.experience_months"] = float64(m)
	}
	highest := 0
	var best *educationDTO
	for i := range p.Education {
		e := &p.Education[i]
		r := profileLevelRank[e.Level]
		if r == 0 {
			continue
		}
		if r > highest || (r == highest && betterEducation(e, best)) {
			highest, best = r, e
		}
	}
	if best != nil {
		f["education.level"] = educationLevelByRank[highest]
		if best.GPA != nil {
			f["education.gpa"] = *best.GPA
		}
		if workflow.NormalizeText(best.Major) != "" {
			f["education.major"] = best.Major
		}
	}
	f["education.meets_job_minimum"] = educationShortfall(minEdu, minGPA, p.Education) == ""
}

// betterEducation: di jenjang yang sama, pilih IPK tertinggi; bila sama, tahun lulus terbaru.
func betterEducation(e, cur *educationDTO) bool {
	if cur == nil {
		return true
	}
	ge, gc := -1.0, -1.0
	if e.GPA != nil {
		ge = *e.GPA
	}
	if cur.GPA != nil {
		gc = *cur.GPA
	}
	if ge != gc {
		return ge > gc
	}
	ye, yc := int32(0), int32(0)
	if e.EndYear != nil {
		ye = *e.EndYear
	}
	if cur.EndYear != nil {
		yc = *cur.EndYear
	}
	return ye > yc
}

// ageOn: usia penuh dalam tahun pada tanggal now. Lahir 29 Februari berulang tahun 1 Maret di tahun bukan kabisat.
func ageOn(bd, now time.Time) int {
	y := now.Year() - bd.Year()
	if now.Month() < bd.Month() || (now.Month() == bd.Month() && now.Day() < bd.Day()) {
		y--
	}
	return y
}

// experienceMonths: total bulan penuh pengalaman kerja, periode yang tumpang tindih dihitung sekali. Pengalaman tanpa
// tanggal selesai dan bukan pekerjaan saat ini tidak dihitung (durasinya tidak diketahui). ok=false bila tidak ada
// pengalaman sama sekali, sehingga "0 bulan" hanya berarti pengalaman yang tercatat memang sangat singkat.
func experienceMonths(xs []experienceDTO, now time.Time) (int, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	type span struct{ a, b time.Time }
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var ss []span
	for _, x := range xs {
		a, err := time.Parse("2006-01-02", x.StartDate)
		if err != nil {
			continue
		}
		var b time.Time
		switch {
		case x.IsCurrent:
			b = today
		case x.EndDate != nil:
			if b, err = time.Parse("2006-01-02", *x.EndDate); err != nil {
				continue
			}
		default:
			continue
		}
		if b.After(today) {
			b = today
		}
		if b.After(a) {
			ss = append(ss, span{a, b})
		}
	}
	sort.Slice(ss, func(i, j int) bool { return ss[i].a.Before(ss[j].a) })
	var days float64
	var cur *span
	for i := range ss {
		s := ss[i]
		if cur != nil && !s.a.After(cur.b) {
			if s.b.After(cur.b) {
				cur.b = s.b
			}
			continue
		}
		if cur != nil {
			days += cur.b.Sub(cur.a).Hours() / 24
		}
		c := s
		cur = &c
	}
	if cur != nil {
		days += cur.b.Sub(cur.a).Hours() / 24
	}
	return int(days / 30.4375), true
}
