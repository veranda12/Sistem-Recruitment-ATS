package reporting

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"ats/db/sqlc"
	"ats/internal/auth"
	"ats/internal/platform"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Laporan hasil tes (BRD Bab 6, pekerjaan 1-7): rekap per jadwal (batch) dan track, pareto alasan gagal, dan ekspor
// metrik psikotes tanpa identitas. Dashboard dan ekspor memakai BuildTests yang sama sehingga angka identik.

// ratingKeys: kategori nilai tinjauan (urutan tampil).
var ratingKeys = []string{"kurang", "cukup", "baik", "baik_sekali"}

type TestFilter struct {
	Track *string `json:"track"`
}

type TestRecapRow struct {
	ScheduleID     *uuid.UUID       `json:"scheduleId"`
	ScheduleName   string           `json:"scheduleName"`
	Track          string           `json:"track"`
	Participants   int64            `json:"participants"`
	Passed         int64            `json:"passed"`
	Failed         int64            `json:"failed"`
	NoVerdict      int64            `json:"noVerdict"`
	PassPercent    *float64         `json:"passPercent"`
	AverageScore   *float64         `json:"averageScore"`
	ReviewRequired int64            `json:"reviewRequired"`
	ReviewPending  int64            `json:"reviewPending"`
	Ratings        map[string]int64 `json:"ratings"`
	scoreSum       float64
	scoreN         int64
}

type ParetoItem struct {
	Key        string  `json:"key"`
	Label      string  `json:"label"`
	Count      int64   `json:"count"`
	Percent    float64 `json:"percent"`
	Cumulative float64 `json:"cumulative"`
}

type TestReport struct {
	Range          Range             `json:"range"`
	Filter         TestFilter        `json:"filter"`
	Definitions    map[string]string `json:"definitions"`
	Rows           []TestRecapRow    `json:"rows"`
	Totals         TestRecapRow      `json:"totals"`
	FailedPackages []ParetoItem      `json:"failedPackages"`
	FailedBattery  []ParetoItem      `json:"failedBattery"`
	results        []sqlc.TestResultsReportRow
}

func testDefinitions(tz string) map[string]string {
	return map[string]string{
		"kohort":         "Hasil ujian yang selesai (dikirim atau waktu habis) pada tanggal (zona " + tz + ") dalam rentang, inklusif. Satu baris per jadwal dan track lowongan.",
		"participants":   "Jumlah hasil ujian (satu per percobaan terakhir yang dinilai), bukan jumlah orang.",
		"passPercent":    "Lulus dibagi (lulus + tidak lulus); hasil tanpa keputusan otomatis (Kraepelin, hasil wajib ditinjau) tidak masuk penyebut. Kosong bila penyebut 0.",
		"averageScore":   "Rata-rata skor hasil yang memiliki skor. Kosong bila tidak ada.",
		"reviewRequired": "Hasil bertanda wajib ditinjau manusia; belum ditinjau = belum ada nilai tinjauan.",
		"ratings":        "Distribusi nilai tinjauan: Kurang 40, Cukup 60, Baik 80, Baik Sekali 100.",
		"failedPackages": "Pareto paket dengan hasil tidak lulus terhadap ambang paket, diurutkan dari terbanyak.",
		"failedBattery":  "Pareto alasan battery tidak lulus: subtes di bawah cut-off (satu per subtes per hasil) dan skor total di bawah ambang bila semua subtes lolos cut-off.",
	}
}

// pct: persen dengan 2 desimal, dibulatkan setengah ke atas memakai bilangan bulat.
func pct(n, d int64) float64 {
	if d <= 0 {
		return 0
	}
	return float64((n*10000+d/2)/d) / 100
}

func finishRow(r *TestRecapRow) {
	if den := r.Passed + r.Failed; den > 0 {
		v := pct(r.Passed, den)
		r.PassPercent = &v
	}
	if r.scoreN > 0 {
		v := float64(int64(r.scoreSum/float64(r.scoreN)*100+0.5)) / 100
		r.AverageScore = &v
	}
}

func addResult(r *TestRecapRow, x sqlc.TestResultsReportRow) {
	r.Participants++
	switch {
	case x.Passed == nil:
		r.NoVerdict++
	case *x.Passed:
		r.Passed++
	default:
		r.Failed++
	}
	if x.Score != nil {
		r.scoreSum += *x.Score
		r.scoreN++
	}
	if x.ReviewRequired {
		r.ReviewRequired++
		if x.ManualCategory == nil {
			r.ReviewPending++
		}
	}
	if x.ManualCategory != nil {
		r.Ratings[*x.ManualCategory]++
	}
}

func newRow() TestRecapRow {
	m := map[string]int64{}
	for _, k := range ratingKeys {
		m[k] = 0
	}
	return TestRecapRow{Ratings: m}
}

// pareto mengurutkan dari terbanyak (kunci menjadi pemecah seri) dan menghitung persen serta persen kumulatif.
func pareto(counts map[string]int64, labels map[string]string) []ParetoItem {
	var total int64
	items := make([]ParetoItem, 0, len(counts))
	for k, n := range counts {
		total += n
		l := labels[k]
		if l == "" {
			l = k
		}
		items = append(items, ParetoItem{Key: k, Label: l, Count: n})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Key < items[j].Key
	})
	var run int64
	for i := range items {
		run += items[i].Count
		items[i].Percent = pct(items[i].Count, total)
		items[i].Cumulative = pct(run, total)
	}
	return items
}

const batteryTotalKey = "(total)"

// batteryReasons: subtes di bawah cut-off; bila tidak ada, alasannya skor total di bawah ambang battery.
func batteryReasons(components []byte) []string {
	var cs []struct {
		PackageKey string `json:"packageKey"`
		Passed     bool   `json:"passed"`
	}
	if json.Unmarshal(components, &cs) != nil {
		return nil
	}
	var out []string
	for _, c := range cs {
		if !c.Passed {
			out = append(out, c.PackageKey)
		}
	}
	if len(out) == 0 {
		out = []string{batteryTotalKey}
	}
	return out
}

func resolveTestFilter(track string) (TestFilter, error) {
	f := TestFilter{}
	if track = strings.TrimSpace(track); track != "" {
		if !slices.Contains(mppTracks, track) {
			return f, platform.ErrValidation(map[string]string{"track": "Track tidak dikenal."})
		}
		f.Track = &track
	}
	return f, nil
}

// BuildTests menghitung laporan dengan scope s. Dipakai dashboard dan worker ekspor.
func BuildTests(ctx context.Context, q *sqlc.Queries, org uuid.UUID, s auth.Scope, r Range, f TestFilter) (TestReport, error) {
	rep := TestReport{Range: r, Filter: f, Definitions: testDefinitions(r.TimeZone), Rows: []TestRecapRow{}, Totals: newRow(),
		FailedPackages: []ParetoItem{}, FailedBattery: []ParetoItem{}}
	rows, err := q.TestResultsReport(ctx, sqlc.TestResultsReportParams{OrgID: org, FromAt: r.FromAt, ToAt: r.ToAt, Track: f.Track,
		OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return rep, err
	}
	rep.results = rows
	type key struct {
		schedule uuid.UUID
		track    string
	}
	idx := map[key]int{}
	pkgCounts, pkgLabels := map[string]int64{}, map[string]string{}
	for _, x := range rows {
		k := key{x.ScheduleID, x.Track}
		i, ok := idx[k]
		if !ok {
			row := newRow()
			id := x.ScheduleID
			row.ScheduleID, row.ScheduleName, row.Track = &id, x.ScheduleName, x.Track
			rep.Rows = append(rep.Rows, row)
			i = len(rep.Rows) - 1
			idx[k] = i
		}
		addResult(&rep.Rows[i], x)
		addResult(&rep.Totals, x)
		if x.Passed != nil && !*x.Passed {
			pkgCounts[x.PackageKey]++
			pkgLabels[x.PackageKey] = x.PackageName
		}
	}
	for i := range rep.Rows {
		finishRow(&rep.Rows[i])
	}
	rep.Totals.ScheduleName = "Total"
	finishRow(&rep.Totals)
	rep.FailedPackages = pareto(pkgCounts, pkgLabels)

	fails, err := q.BatteryFailuresReport(ctx, sqlc.BatteryFailuresReportParams{OrgID: org, FromAt: r.FromAt, ToAt: r.ToAt, Track: f.Track,
		OrgWide: s.OrgWide, UnitIds: s.Units, JobIds: s.Jobs})
	if err != nil {
		return rep, err
	}
	batCounts, batLabels := map[string]int64{}, map[string]string{batteryTotalKey: "Skor total di bawah ambang battery"}
	for _, b := range fails {
		for _, reason := range batteryReasons(b.Components) {
			batCounts[reason]++
		}
	}
	rep.FailedBattery = pareto(batCounts, batLabels)
	return rep, nil
}

// GET /reports/tests?from=&to=&track= (reports.read)
func (h *Handler) Tests(c *gin.Context) {
	p := auth.Current(c)
	ctx := c.Request.Context()
	r, err := ParseRange(c.Query("from"), c.Query("to"), h.orgTZ(ctx))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	f, err := resolveTestFilter(c.Query("track"))
	if err != nil {
		platform.Fail(c, err)
		return
	}
	rep, err := BuildTests(ctx, h.Q, h.OrgID, p.Scope(auth.PermReportsRead), r, f)
	if err != nil {
		platform.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rep)
}

func dec(v float64) string { return strings.Replace(strconv.FormatFloat(v, 'f', 2, 64), ".", ",", 1) }

func optDec(v *float64) string {
	if v == nil {
		return ""
	}
	return dec(*v)
}

// testsCSV: satu baris per jadwal dan track (angka sama dengan dashboard); desimal memakai koma.
func testsCSV(rep TestReport) [][]string {
	rows := [][]string{{"jadwal", "track", "peserta", "lulus", "tidak_lulus", "tanpa_keputusan", "persen_lulus", "rata_rata_skor", "wajib_ditinjau",
		"belum_ditinjau", "tinjauan_kurang", "tinjauan_cukup", "tinjauan_baik", "tinjauan_baik_sekali"}}
	for _, x := range rep.Rows {
		rows = append(rows, []string{SafeCell(x.ScheduleName), x.Track, i64(x.Participants), i64(x.Passed), i64(x.Failed), i64(x.NoVerdict),
			optDec(x.PassPercent), optDec(x.AverageScore), i64(x.ReviewRequired), i64(x.ReviewPending),
			i64(x.Ratings["kurang"]), i64(x.Ratings["cukup"]), i64(x.Ratings["baik"]), i64(x.Ratings["baik_sekali"])})
	}
	return rows
}

// psikotesCSV: metrik per peserta tanpa nama, email, atau NIK; peserta hanya dikenal lewat kode P-XXXXXXXX (sama dengan layar hasil).
func psikotesCSV(rep TestReport) [][]string {
	rows := [][]string{{"kode_peserta", "jadwal", "track", "jenis_tes", "paket", "skor", "lulus", "wajib_ditinjau", "nilai_tinjauan", "kecepatan",
		"ketelitian_persen", "keajegan", "ketahanan", "tertinggi", "terendah", "dijawab", "salah", "per_menit", "konsistensi", "jawaban_per_kolom"}}
	for _, x := range rep.results {
		kind, m := psikotesMetrics(x.Metrics)
		if kind == "" {
			continue
		}
		passed := ""
		if x.Passed != nil {
			passed = map[bool]string{true: "ya", false: "tidak"}[*x.Passed]
		}
		review := map[bool]string{true: "ya", false: "tidak"}[x.ReviewRequired]
		cat := ""
		if x.ManualCategory != nil {
			cat = *x.ManualCategory
		}
		rows = append(rows, []string{"P-" + strings.ToUpper(x.AttemptID.String()[:8]), SafeCell(x.ScheduleName), x.Track, kind, SafeCell(x.PackageName),
			optDec(x.Score), passed, review, cat, m["speed"], m["accuracy"], m["stability"], m["endurance"], m["highest"], m["lowest"],
			m["answered"], m["wrong"], m["perMinute"], m["consistency"], m["series"]})
	}
	return rows
}

// psikotesMetrics mengenali jenis tes dari bentuk metrik (kraepelin, ketelitian, sikap) dan menyiapkan sel CSV. Jenis kosong = bukan psikotes.
func psikotesMetrics(raw []byte) (string, map[string]string) {
	var m map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return "", nil
	}
	// null (mis. konsistensi tanpa pasangan) harus kosong, bukan 0.
	num := func(k string) string {
		var v float64
		if string(m[k]) == "null" || json.Unmarshal(m[k], &v) != nil {
			return ""
		}
		return dec(v)
	}
	whole := func(k string) string {
		var v float64
		if string(m[k]) == "null" || json.Unmarshal(m[k], &v) != nil {
			return ""
		}
		return strconv.FormatInt(int64(v), 10)
	}
	out := map[string]string{}
	switch {
	case m["perColumn"] != nil:
		var cols []struct {
			Answered int `json:"answered"`
		}
		_ = json.Unmarshal(m["perColumn"], &cols)
		parts := make([]string, len(cols))
		for i, c := range cols {
			parts[i] = strconv.Itoa(c.Answered)
		}
		out["speed"], out["accuracy"], out["stability"], out["endurance"] = num("speed"), num("accuracy"), whole("stability"), num("endurance")
		out["highest"], out["lowest"], out["answered"], out["wrong"] = whole("highest"), whole("lowest"), whole("totalAnswered"), whole("totalWrong")
		out["series"] = strings.Join(parts, "|")
		return "kraepelin", out
	case m["perPage"] != nil:
		out["accuracy"], out["answered"], out["wrong"], out["perMinute"] = num("accuracy"), whole("totalAnswered"), whole("totalWrong"), num("perMinute")
		return "ketelitian", out
	case m["dimensions"] != nil:
		out["answered"], out["consistency"] = whole("answered"), num("consistency")
		return "sikap", out
	}
	return "", nil
}
