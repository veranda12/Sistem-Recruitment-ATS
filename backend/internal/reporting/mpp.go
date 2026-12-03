package reporting

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Laporan MPP Fulfillment per PTK (BRD Bab 6, laporan no. 1). Dashboard dan ekspor memakai BuildMPP yang sama
// sehingga angka JSON dan CSV identik untuk filter yang sama.

// mppTracks: tiga track bawaan, kini hanya dipakai filter laporan hasil tes (tests.go) karena battery ujian
// (modul Developer 1) masih tiga track. Laporan MPP memakai master track (2-9, migrasi 0040).
var mppTracks = []string{"OPERATOR", "STAFF", "MT_S1_D4"}

type MPPFilter struct {
	Track *string    `json:"track"`
	Unit  *string    `json:"unit"`
	unit  *uuid.UUID // ID unit hasil resolusi kode
}

type MPPRow struct {
	RequisitionID  uuid.UUID `json:"requisitionId"`
	Title          string    `json:"title"`
	Track          string    `json:"track"`
	UnitCode       string    `json:"unitCode"`
	UnitName       string    `json:"unitName"`
	Location       string    `json:"location"`
	ApprovedAt     time.Time `json:"approvedAt"`
	ApprovedDate   string    `json:"approvedDate"`
	Headcount      int64     `json:"headcount"`
	TotalQuota     int64     `json:"totalQuota"`
	Applications   int64     `json:"applications"`
	Candidates     int64     `json:"candidates"`
	Active         int64     `json:"active"`
	Hired          int64     `json:"hired"`
	Gap            int64     `json:"gap"`
	FilledPercent  float64   `json:"filledPercent"`
	FilledDate     *string   `json:"filledDate"`
	TimeToFillDays *int      `json:"timeToFillDays"`
}

type MPPTrackTotal struct {
	Track         string  `json:"track"`
	Requisitions  int64   `json:"requisitions"`
	Headcount     int64   `json:"headcount"`
	TotalQuota    int64   `json:"totalQuota"`
	Applications  int64   `json:"applications"`
	Active        int64   `json:"active"`
	Hired         int64   `json:"hired"`
	Gap           int64   `json:"gap"`
	FilledPercent float64 `json:"filledPercent"`
	filled        int64
}

type MPPReport struct {
	Range       Range             `json:"range"`
	Filter      MPPFilter         `json:"filter"`
	Definitions map[string]string `json:"definitions"`
	Rows        []MPPRow          `json:"rows"`
	Tracks      []MPPTrackTotal   `json:"tracks"`
}

// fillStats: gap = maks(headcount - hired, 0); persen terpenuhi = min(hired, headcount) / headcount dengan 2 desimal,
// dibulatkan setengah ke atas memakai bilangan bulat (tanpa galat float), tidak pernah di atas 100.
func fillStats(headcount, hired int64) (filled, gap int64, percent float64) {
	filled = min(hired, headcount)
	gap = headcount - filled
	if headcount <= 0 {
		return filled, 0, 0
	}
	bp := (filled*10000 + headcount/2) / headcount
	return filled, gap, float64(bp) / 100
}

// daysBetween: selisih hari kalender di zona organisasi (bukan 24 jam bergulir).
func daysBetween(loc *time.Location, from, to time.Time) int {
	a, b := from.In(loc), to.In(loc)
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(db.Sub(da).Hours() / 24)
}

func mppDefinitions(tz string) map[string]string {
	return map[string]string{
		"kohort":       "PTK berstatus disetujui dengan tanggal persetujuan (zona " + tz + ") dalam rentang, inklusif. PTK draft, diajukan, ditolak, dan dibatalkan tidak dihitung.",
		"totalQuota":   "Jumlah kuota semua lowongan yang dibuat dari PTK ini (draft, terbit, dan tutup).",
		"applications": "Jumlah lamaran ke lowongan dari PTK ini. Satu kandidat yang melamar dua lowongan dari PTK yang sama dihitung dua.",
		"candidates":   "Jumlah orang unik di antara lamaran tersebut. Tidak dijumlahkan lintas PTK karena satu orang bisa melamar beberapa PTK.",
		"active":       "Lamaran yang statusnya masih berjalan saat ini.",
		"hired":        "Lamaran berstatus diterima saat ini (satu kursi terisi per lamaran).",
		"gap":          "Headcount dikurangi diterima, paling kecil 0.",
		"filled":       "Diterima (paling banyak sebesar headcount) dibagi headcount, 2 desimal, dibulatkan setengah ke atas.",
		"timeToFill":   "Hari kalender (zona " + tz + ") dari tanggal PTK disetujui sampai tanggal hire yang mengisi kursi terakhir (hire ke-headcount menurut waktu). Kosong bila PTK belum penuh.",
	}
}

// resolveMPPFilter memvalidasi track (ada di master, termasuk nonaktif) dan kode unit (harus unit organisasi ini).
func resolveMPPFilter(ctx context.Context, q *sqlc.Queries, org uuid.UUID, track, unit string) (MPPFilter, error) {
	f := MPPFilter{}
	fe := map[string]string{}
	if track = strings.TrimSpace(track); track != "" {
		codes, err := platform.TrackCodes(ctx, q, org, false)
		if err != nil {
			return f, err
		}
		if !slices.Contains(codes, track) {
			fe["track"] = "Track tidak dikenal."
		} else {
			f.Track = &track
		}
	}
	if unit = strings.TrimSpace(unit); unit != "" {
		units, err := q.ListUnits(ctx, org)
		if err != nil {
			return f, err
		}
		for _, u := range units {
			if u.Code == unit {
				id := u.ID
				f.Unit, f.unit = &unit, &id
			}
		}
		if f.unit == nil {
			fe["unit"] = "Unit tidak dikenal."
		}
	}
	if len(fe) > 0 {
		return f, platform.ErrValidation(fe)
	}
	return f, nil
}

// BuildMPP menghitung laporan dengan scope s. Dipakai dashboard dan worker ekspor.
func BuildMPP(ctx context.Context, q *sqlc.Queries, org uuid.UUID, s auth.Scope, r Range, f MPPFilter) (MPPReport, error) {
	rep := MPPReport{Range: r, Filter: f, Definitions: mppDefinitions(r.TimeZone), Rows: []MPPRow{}, Tracks: []MPPTrackTotal{}}
	loc, err := time.LoadLocation(r.TimeZone)
	if err != nil {
		return rep, err
	}
	rows, err := q.MPPFulfillment(ctx, sqlc.MPPFulfillmentParams{OrgID: org, FromAt: r.FromAt, ToAt: r.ToAt, Track: f.Track, UnitID: f.unit,
		OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return rep, err
	}
	totals := map[string]*MPPTrackTotal{}
	for _, x := range rows {
		if x.DecidedAt == nil {
			continue // status approved selalu punya decided_at; jaga-jaga data lama
		}
		hc := int64(x.Headcount)
		filled, gap, pct := fillStats(hc, x.Hired)
		row := MPPRow{RequisitionID: x.ID, Title: x.Title, Track: x.Track, UnitCode: x.UnitCode, UnitName: x.UnitName,
			Location: x.LocationName + ", " + x.City, ApprovedAt: *x.DecidedAt, ApprovedDate: x.DecidedAt.In(loc).Format("2006-01-02"),
			Headcount: hc, TotalQuota: x.TotalQuota, Applications: x.Applications, Candidates: x.Candidates, Active: x.Active,
			Hired: x.Hired, Gap: gap, FilledPercent: pct}
		if x.FilledAt != nil {
			d := x.FilledAt.In(loc).Format("2006-01-02")
			n := daysBetween(loc, *x.DecidedAt, *x.FilledAt)
			row.FilledDate, row.TimeToFillDays = &d, &n
		}
		rep.Rows = append(rep.Rows, row)
		t := totals[x.Track]
		if t == nil {
			t = &MPPTrackTotal{Track: x.Track}
			totals[x.Track] = t
		}
		t.Requisitions++
		t.Headcount += hc
		t.TotalQuota += x.TotalQuota
		t.Applications += x.Applications
		t.Active += x.Active
		t.Hired += x.Hired
		t.Gap += gap
		t.filled += filled
	}
	// Total per track urut master (sort_order); track nonaktif tetap dihitung bila punya data.
	codes, err := platform.TrackCodes(ctx, q, org, false)
	if err != nil {
		return rep, err
	}
	for _, k := range codes {
		if t := totals[k]; t != nil {
			if t.Headcount > 0 {
				t.FilledPercent = float64((t.filled*10000+t.Headcount/2)/t.Headcount) / 100
			}
			rep.Tracks = append(rep.Tracks, *t)
		}
	}
	return rep, nil
}

// GET /reports/mpp?from=&to=&track=&unit= (reports.read)
func (h *Handler) MPP(c *gin.Context) {
	p := auth.Current(c)
	ctx := c.Request.Context()
	r, err := ParseRange(c.Query("from"), c.Query("to"), h.orgTZ(ctx))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	f, err := resolveMPPFilter(ctx, h.Q, h.OrgID, c.Query("track"), c.Query("unit"))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rep, err := BuildMPP(ctx, h.Q, h.OrgID, p.Scope(auth.PermReportsRead), r, f)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rep)
}

// mppCSV: satu baris per PTK; desimal memakai koma (CSV ber-pemisah titik koma untuk Excel lokal Indonesia).
func mppCSV(rep MPPReport) [][]string {
	rows := [][]string{{"ptk", "track", "unit", "lokasi", "tanggal_disetujui", "headcount", "total_kuota", "lamaran", "kandidat_unik",
		"aktif", "diterima", "gap", "persen_terpenuhi", "tanggal_terpenuhi", "time_to_fill_hari"}}
	for _, x := range rep.Rows {
		filledDate, ttf := "", ""
		if x.FilledDate != nil {
			filledDate, ttf = *x.FilledDate, strconv.Itoa(*x.TimeToFillDays)
		}
		rows = append(rows, []string{SafeCell(x.Title), x.Track, SafeCell(x.UnitName), SafeCell(x.Location), x.ApprovedDate, i64(x.Headcount),
			i64(x.TotalQuota), i64(x.Applications), i64(x.Candidates), i64(x.Active), i64(x.Hired), i64(x.Gap),
			strings.Replace(strconv.FormatFloat(x.FilledPercent, 'f', 2, 64), ".", ",", 1), filledDate, ttf})
	}
	return rows
}
