package app

import (
	"strings"
	"testing"
	"time"
)

// UAT pekerjaan 1, bagian 3: kartu peserta/absensi dan laporan hasil tes. Nomor kasus mengikuti docs/handover/uat-assessment.md.

func TestUATAbsensi(t *testing.T) {
	e := uatEnv(t)
	hr, openSID := e.ketelitianPackage("uat-hadir", 25, 120, 10, 40)
	sid := e.attendanceSchedule(hr, "uat-hadir", true)
	c1, inv1 := e.invited(hr, sid, "uath1@contoh.test", "3201014507998041")
	c2, inv2 := e.invited(hr, sid, "uath2@contoh.test", "3201014507998042")
	c3, invOpen := e.invited(hr, openSID, "uath3@contoh.test", "3201014507998043")
	code1 := idOf(c1.do("GET", "/exam-invitations/"+inv1+"/card", nil), "code")
	codeOpen := idOf(c3.do("GET", "/exam-invitations/"+invOpen+"/card", nil), "code")
	post := func(c *client, body map[string]any) resp {
		return c.do("POST", "/exam-schedules/"+sid+"/attendance", body)
	}

	t.Run("UAT-H01 kartu: kode berformat tetap, stabil, dan unik per peserta", func(t *testing.T) {
		if len(strings.ReplaceAll(code1, "-", "")) != 12 || code1[4] != '-' || code1[9] != '-' {
			t.Fatalf("format: %q", code1)
		}
		if again := idOf(c1.do("GET", "/exam-invitations/"+inv1+"/card", nil), "code"); again != code1 {
			t.Fatal("kode berubah")
		}
		if code2 := idOf(c2.do("GET", "/exam-invitations/"+inv2+"/card", nil), "code"); code2 == code1 {
			t.Fatal("kode kembar")
		}
	})
	t.Run("UAT-H02 kartu orang lain, tanpa login, dan undangan tidak ada", func(t *testing.T) {
		expect(t, c1.do("GET", "/exam-invitations/"+inv2+"/card", nil), 404, "kartu orang lain")
		expect(t, e.client().do("GET", "/exam-invitations/"+inv1+"/card", nil), 401, "tanpa login")
		expect(t, c1.do("GET", "/exam-invitations/00000000-0000-0000-0000-000000000000/card", nil), 404, "undangan tidak ada")
		expect(t, c1.do("GET", "/exam-invitations/bukan-uuid/card", nil), 404, "bukan UUID")
		expect(t, hr.do("GET", "/exam-invitations/"+inv1+"/card", nil), 403, "staf tidak punya kartu")
	})
	t.Run("UAT-H03 belum hadir: ujian ditolak, jadwal tanpa kewajiban tetap bisa", func(t *testing.T) {
		expectCode(t, c1.do("POST", "/exam-invitations/"+inv1+"/start", nil), 409, "attendance_required", "belum hadir")
		expect(t, c3.do("POST", "/exam-invitations/"+invOpen+"/start", nil), 201, "jadwal tanpa kewajiban")
	})
	t.Run("UAT-H04 check-in: hanya pengawas berizin", func(t *testing.T) {
		expect(t, post(e.client().mustLogin("rekruter.ops@arunika.example"), map[string]any{"code": code1}), 403, "recruiter")
		expect(t, post(c1, map[string]any{"code": code1}), 403, "kandidat check-in sendiri")
		expect(t, post(e.client(), map[string]any{"code": code1}), 401, "tanpa login")
		if e.count(`SELECT count(*) FROM exam_attendance`) != 0 {
			t.Fatal("absensi tercatat oleh pihak tak berizin")
		}
	})
	t.Run("UAT-H05 kode salah, kosong, atau milik jadwal lain ditolak", func(t *testing.T) {
		expect(t, post(hr, map[string]any{"code": "AAAA-BBBB-CCCC"}), 404, "kode acak")
		expect(t, post(hr, map[string]any{"code": codeOpen}), 404, "kode dari jadwal lain")
		expect(t, post(hr, map[string]any{"code": "   "}), 422, "kode spasi")
		expect(t, post(hr, map[string]any{}), 422, "tanpa kode dan tanpa peserta")
		expect(t, post(hr, map[string]any{"code": code1[:8]}), 404, "kode terpotong")
		if e.count(`SELECT count(*) FROM exam_attendance`) != 0 {
			t.Fatal("kode salah mencatat absensi")
		}
	})
	t.Run("UAT-H06 check-in lewat kode: huruf kecil dan tanpa tanda hubung dikenali, ulang tidak menggandakan", func(t *testing.T) {
		in := post(hr, map[string]any{"code": strings.ToLower(strings.ReplaceAll(code1, "-", ""))})
		expect(t, in, 200, "check-in")
		if in.Body["alreadyCheckedIn"] != false {
			t.Fatalf("check-in: %s", in.Raw)
		}
		dup := post(hr, map[string]any{"code": code1})
		if dup.Body["alreadyCheckedIn"] != true || dup.Body["checkedInAt"] != in.Body["checkedInAt"] {
			t.Fatalf("check-in ulang: %s", dup.Raw)
		}
		if e.count(`SELECT count(*) FROM exam_attendance WHERE participant_id = $1`, inv1) != 1 {
			t.Fatal("baris absensi ganda")
		}
		expect(t, c1.do("POST", "/exam-invitations/"+inv1+"/start", nil), 201, "mulai setelah hadir")
	})
	t.Run("UAT-H07 check-in manual: wajib alasan, panjang dibatasi, peserta lain jadwal ditolak", func(t *testing.T) {
		expect(t, post(hr, map[string]any{"participantId": inv2}), 422, "tanpa alasan")
		expect(t, post(hr, map[string]any{"participantId": inv2, "note": "abc"}), 422, "alasan terlalu pendek")
		expect(t, post(hr, map[string]any{"participantId": inv2, "note": strings.Repeat("x", 501)}), 422, "alasan 501 karakter")
		expect(t, post(hr, map[string]any{"participantId": invOpen, "note": "Peserta dari jadwal lain"}), 404, "peserta jadwal lain")
		expect(t, post(hr, map[string]any{"participantId": "00000000-0000-0000-0000-000000000000", "note": "Peserta tidak ada"}), 404, "peserta tidak ada")
		expectCode(t, c2.do("POST", "/exam-invitations/"+inv2+"/start", nil), 409, "attendance_required", "masih ditolak")
		expect(t, post(hr, map[string]any{"participantId": inv2, "note": "Kartu tertinggal, KTP diperiksa"}), 200, "manual valid")
		expect(t, c2.do("POST", "/exam-invitations/"+inv2+"/start", nil), 201, "mulai setelah manual")
	})
	t.Run("UAT-H08 absensi append-only, diaudit, dan terlihat di monitor", func(t *testing.T) {
		if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.attendance'`); n != 2 {
			t.Fatalf("audit = %d", n)
		}
		if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.attendance' AND reason LIKE 'Kartu tertinggal%'`); n != 1 {
			t.Fatal("alasan manual tidak masuk audit")
		}
		for _, sql := range []string{`DELETE FROM exam_attendance`, `UPDATE exam_attendance SET method = 'qr'`} {
			if _, err := e.pool.Exec(t.Context(), sql); err == nil {
				t.Fatalf("absensi dapat diubah: %s", sql)
			}
		}
		mon := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil)
		for _, raw := range mon.Body["participants"].([]any) {
			if raw.(map[string]any)["attendedAt"] == nil {
				t.Fatalf("monitor tanpa waktu hadir: %v", raw)
			}
		}
	})
	t.Run("UAT-H09 pembatas percobaan: tebakan kode beruntun akhirnya ditolak 429", func(t *testing.T) {
		e2 := newEnv(t) // skala limiter bawaan (1): batas 120 percobaan per pengawas
		hr2, _ := e2.ketelitianPackage("uat-hadir2", 25, 120, 10, 40)
		sid2 := e2.attendanceSchedule(hr2, "uat-hadir2", true)
		e2.invited(hr2, sid2, "uath9@contoh.test", "3201014507998049")
		limited := false
		for i := 0; i < 130 && !limited; i++ {
			limited = hr2.do("POST", "/exam-schedules/"+sid2+"/attendance", map[string]any{"code": "AAAA-BBBB-CCCC"}).Status == 429
		}
		if !limited {
			t.Fatal("tebakan kode tidak dibatasi")
		}
	})
}

func TestUATLaporanHasilTes(t *testing.T) {
	e := uatEnv(t)
	hr, sid := e.ketelitianPackage("uat-lap", 25, 120, 10, 40)
	ca, ia := e.invited(hr, sid, "uatl1@contoh.test", "3201014507998051")
	cb, ib := e.invited(hr, sid, "uatl2@contoh.test", "3201014507998052")
	finishKetelitian(t, ca, ia, "a", false)
	finishKetelitian(t, cb, ib, "b", true)
	khr, ksid := e.kraepelinPackage("uat-lap-kr", map[string]any{"columns": 5, "rows": 10, "secondsPerColumn": 10})
	ka := e.uatStart(khr, ksid, "uatl3@contoh.test", "3201014507998053")
	expect(t, ka.submit(t, "uat-l-kr-submit"), 200, "kirim kraepelin")
	rowOf := func(rep resp, name string) map[string]any {
		for _, r := range rep.Body["rows"].([]any) {
			if m := r.(map[string]any); m["scheduleName"] == name {
				return m
			}
		}
		t.Fatalf("baris %q tidak ada: %s", name, rep.Raw)
		return nil
	}

	t.Run("UAT-L01 rekap: lulus, tidak lulus, persen, dan rata-rata skor benar", func(t *testing.T) {
		rep := hr.do("GET", "/reports/tests", nil)
		expect(t, rep, 200, "laporan")
		row := rowOf(rep, "Ketelitian uat-lap")
		for k, want := range map[string]float64{"participants": 2, "passed": 1, "failed": 1, "noVerdict": 0, "passPercent": 50, "averageScore": 50} {
			if row[k].(float64) != want {
				t.Fatalf("%s = %v, want %v", k, row[k], want)
			}
		}
		if tot := rep.Body["totals"].(map[string]any); tot["participants"].(float64) != 3 {
			t.Fatalf("total peserta: %v", tot)
		}
	})
	t.Run("UAT-L02 Kraepelin: tanpa keputusan otomatis, wajib ditinjau, lalu masuk distribusi nilai tinjauan", func(t *testing.T) {
		row := rowOf(hr.do("GET", "/reports/tests", nil), "Psikotes uat-lap-kr")
		if row["noVerdict"].(float64) != 1 || row["reviewRequired"].(float64) != 1 || row["reviewPending"].(float64) != 1 || row["passPercent"] != nil {
			t.Fatalf("sebelum tinjauan: %v", row)
		}
		expect(t, hr.do("POST", "/exam-attempts/"+ka.att+"/review-score", map[string]any{"category": "baik"}), 200, "nilai tinjauan")
		row = rowOf(hr.do("GET", "/reports/tests", nil), "Psikotes uat-lap-kr")
		if row["reviewPending"].(float64) != 0 || row["ratings"].(map[string]any)["baik"].(float64) != 1 {
			t.Fatalf("setelah tinjauan: %v", row)
		}
	})
	t.Run("UAT-L03 pareto paket tidak lulus", func(t *testing.T) {
		fp := hr.do("GET", "/reports/tests", nil).Body["failedPackages"].([]any)
		if len(fp) != 1 || fp[0].(map[string]any)["key"] != "uat-lap" || fp[0].(map[string]any)["count"].(float64) != 1 {
			t.Fatalf("pareto: %v", fp)
		}
	})
	t.Run("UAT-L04 filter track dan rentang tanggal", func(t *testing.T) {
		if r := hr.do("GET", "/reports/tests?track=STAFF", nil); len(r.Body["rows"].([]any)) != 0 {
			t.Fatalf("track STAFF: %s", r.Raw)
		}
		if r := hr.do("GET", "/reports/tests?track=OPERATOR", nil); len(r.Body["rows"].([]any)) != 2 {
			t.Fatalf("track OPERATOR: %s", r.Raw)
		}
		if r := hr.do("GET", "/reports/tests?from=2020-01-01&to=2020-01-31", nil); len(r.Body["rows"].([]any)) != 0 {
			t.Fatalf("rentang lama: %s", r.Raw)
		}
		today := time.Now().Format("2006-01-02")
		if r := hr.do("GET", "/reports/tests?from="+today+"&to="+today, nil); len(r.Body["rows"].([]any)) != 2 {
			t.Fatalf("rentang hari ini (inklusif): %s", r.Raw)
		}
	})
	t.Run("UAT-L05 parameter tidak valid ditolak 422", func(t *testing.T) {
		for name, q := range map[string]string{
			"track salah":      "track=DIREKSI",
			"from > to":        "from=2026-12-31&to=2026-01-01",
			"format tanggal":   "from=31-12-2026",
			"lebih dari 2 thn": "from=2020-01-01&to=2026-12-31",
			"tanggal ngawur":   "from=2026-13-45&to=2026-14-99",
		} {
			if r := hr.do("GET", "/reports/tests?"+q, nil); r.Status != 422 {
				t.Fatalf("%s: status %d %s", name, r.Status, r.Raw)
			}
		}
	})
	t.Run("UAT-L06 hak akses laporan: recruiter, kandidat, tanpa login, dan unit lain", func(t *testing.T) {
		expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("GET", "/reports/tests", nil), 403, "recruiter")
		expect(t, e.client().mustLogin("sari.kandidat@contoh.test").do("GET", "/reports/tests", nil), 403, "kandidat")
		expect(t, e.client().do("GET", "/reports/tests", nil), 401, "tanpa login")
		other := e.client().mustLogin("hr.ti@arunika.example").do("GET", "/reports/tests", nil)
		expect(t, other, 200, "HR unit lain")
		if len(other.Body["rows"].([]any)) != 0 {
			t.Fatalf("HR unit TI melihat hasil unit Operasional: %s", other.Raw)
		}
		if admin := e.client().mustLogin("admin@arunika.example").do("GET", "/reports/tests", nil); len(admin.Body["rows"].([]any)) != 2 {
			t.Fatalf("Super Admin harus melihat semua: %s", admin.Raw)
		}
	})
	t.Run("UAT-L07 ekspor: izin, jenis tidak dikenal, dan filter salah", func(t *testing.T) {
		body := func(kind string) map[string]any {
			return map[string]any{"kind": kind, "from": "2026-01-01", "to": "2027-12-31"}
		}
		rec := e.client().mustLogin("rekruter.ops@arunika.example")
		expect(t, rec.do("POST", "/reports/exports", body("tests")), 403, "recruiter rekap")
		expect(t, rec.do("POST", "/reports/exports", body("psikotes")), 403, "recruiter metrik")
		expect(t, e.client().do("POST", "/reports/exports", body("tests")), 401, "tanpa login")
		expect(t, hr.do("POST", "/reports/exports", body("tidak-ada")), 422, "jenis tidak dikenal")
		bad := body("psikotes")
		bad["track"] = "DIREKSI"
		expect(t, hr.do("POST", "/reports/exports", bad), 422, "track salah")
		bad = body("tests")
		bad["from"], bad["to"] = "2027-12-31", "2026-01-01"
		expect(t, hr.do("POST", "/reports/exports", bad), 422, "rentang terbalik")
	})
	t.Run("UAT-L08 ekspor rekap: angka sama dengan layar dan nama berawalan = dinetralkan", func(t *testing.T) {
		expect(t, hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "uat-lap", "name": "=SUM(1+1)", "opensAt": time.Now().Add(-time.Hour).UTC(),
			"closesAt": time.Now().Add(24 * time.Hour).UTC()}), 201, "jadwal berawalan =")
		sid2 := e.scalarText(`SELECT id::text FROM exam_schedules WHERE name = '=SUM(1+1)'`)
		cx, ix := e.invited(hr, sid2, "uatl4@contoh.test", "3201014507998054")
		finishKetelitian(t, cx, ix, "c", false)
		recap := e.downloadCSV(hr, "tests", "")
		found := false
		sum := 0
		for _, r := range recap[1:] {
			if strings.HasPrefix(r[0], "'=") {
				found = true
			}
			if strings.HasPrefix(r[0], "=") {
				t.Fatalf("sel formula tidak dinetralkan: %q", r[0])
			}
			sum += mustAtoi(t, r[2])
		}
		if !found {
			t.Fatalf("baris jadwal berawalan = tidak ada: %v", recap)
		}
		if sum != 4 {
			t.Fatalf("total peserta di CSV = %d, want 4", sum)
		}
	})
	t.Run("UAT-L09 ekspor metrik: Kraepelin memuat deret jawaban per kolom, semua tanpa identitas", func(t *testing.T) {
		met := e.downloadCSV(hr, "psikotes", "")
		kinds := map[string]int{}
		for _, r := range met[1:] {
			kinds[r[3]]++
			joined := strings.Join(r, ";")
			for _, leak := range []string{"uatl", "contoh.test", "3201014507998"} {
				if strings.Contains(joined, leak) {
					t.Fatalf("ekspor memuat identitas %q: %v", leak, r)
				}
			}
			if r[3] == "kraepelin" && strings.Count(r[19], "|") != 4 {
				t.Fatalf("deret per kolom Kraepelin (5 kolom): %q", r[19])
			}
		}
		if kinds["kraepelin"] != 1 || kinds["ketelitian"] != 3 {
			t.Fatalf("jenis tes di ekspor: %v", kinds)
		}
		if only := e.downloadCSV(hr, "psikotes", "STAFF"); len(only) != 1 {
			t.Fatalf("ekspor track STAFF harus hanya header: %v", only)
		}
	})
}
