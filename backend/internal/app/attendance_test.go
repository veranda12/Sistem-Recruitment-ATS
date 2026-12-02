package app

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Pekerjaan 1-6: kartu peserta (kode QR) dan absensi sesi.

func (e *env) attendanceSchedule(hr *client, key string, required bool) string {
	e.t.Helper()
	r := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": key, "name": "Absensi " + key, "attendanceRequired": required,
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC()})
	expect(e.t, r, 201, "jadwal absensi")
	return idOf(r, "id")
}

func TestAttendanceCardAndCheckIn(t *testing.T) {
	e := newEnv(t)
	hr, openSID := e.ketelitianPackage("tes-hadir", 25, 120, 10, 40)
	sid := e.attendanceSchedule(hr, "tes-hadir", true)
	c1, inv1 := e.invited(hr, sid, "hadir1@contoh.test", "3201014507997021")
	c2, inv2 := e.invited(hr, sid, "hadir2@contoh.test", "3201014507997022")
	c3, openInv := e.invited(hr, openSID, "hadir3@contoh.test", "3201014507997023")

	// Kartu: milik sendiri saja, kode 12 karakter dan tidak bocor ke undangan lain.
	card := c1.do("GET", "/exam-invitations/"+inv1+"/card", nil)
	expect(t, card, 200, "kartu")
	code := idOf(card, "code")
	if len(strings.ReplaceAll(code, "-", "")) != 12 || card.Body["attendanceRequired"] != true || card.Body["attendedAt"] != nil {
		t.Fatalf("kartu: %s", card.Raw)
	}
	expect(t, c1.do("GET", "/exam-invitations/"+inv2+"/card", nil), 404, "kartu orang lain")
	code2 := idOf(c2.do("GET", "/exam-invitations/"+inv2+"/card", nil), "code")
	if code == code2 {
		t.Fatal("dua peserta memiliki kode sama")
	}
	if again := idOf(c1.do("GET", "/exam-invitations/"+inv1+"/card", nil), "code"); again != code {
		t.Fatal("kode kartu berubah antarpermintaan")
	}

	// Belum hadir: tidak bisa mulai. Jadwal tanpa kewajiban tidak terpengaruh.
	expectCode(t, c1.do("POST", "/exam-invitations/"+inv1+"/start", nil), 409, "attendance_required", "belum hadir")

	// Hak akses dan validasi check-in.
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	expect(t, rec.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"code": code}), 403, "recruiter")
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"code": ""}), 422, "kode kosong")
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"code": "AAAA-BBBB-CCCC"}), 404, "kode tidak dikenal")
	expect(t, hr.do("POST", "/exam-schedules/"+openSID+"/attendance", map[string]any{"code": code}), 404, "kode dari jadwal lain")
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"participantId": inv2, "note": "x"}), 422, "manual tanpa alasan")

	// Check-in lewat kode (huruf kecil dan tanpa tanda hubung tetap dikenali), lalu ulang tanpa baris ganda.
	in := hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"code": strings.ToLower(strings.ReplaceAll(code, "-", " "))})
	expect(t, in, 200, "check-in")
	if in.Body["alreadyCheckedIn"] != false || in.Body["candidateName"] == nil {
		t.Fatalf("check-in: %s", in.Raw)
	}
	dup := hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"code": code})
	expect(t, dup, 200, "check-in ulang")
	if dup.Body["alreadyCheckedIn"] != true || dup.Body["checkedInAt"] != in.Body["checkedInAt"] {
		t.Fatalf("check-in ulang: %s", dup.Raw)
	}
	if n := e.count(`SELECT count(*) FROM exam_attendance WHERE schedule_id = $1`, sid); n != 1 {
		t.Fatalf("baris absensi = %d", n)
	}
	if card := c1.do("GET", "/exam-invitations/"+inv1+"/card", nil); card.Body["attendedAt"] == nil {
		t.Fatal("kartu tidak menampilkan status hadir")
	}

	// Setelah hadir peserta bisa mulai; peserta 2 masuk lewat check-in manual beralasan.
	expect(t, c1.do("POST", "/exam-invitations/"+inv1+"/start", nil), 201, "mulai setelah hadir")
	expectCode(t, c2.do("POST", "/exam-invitations/"+inv2+"/start", nil), 409, "attendance_required", "peserta 2 belum hadir")
	expect(t, hr.do("POST", "/exam-schedules/"+sid+"/attendance", map[string]any{"participantId": inv2, "note": "Kartu tertinggal, identitas diperiksa"}), 200, "check-in manual")
	expect(t, c2.do("POST", "/exam-invitations/"+inv2+"/start", nil), 201, "peserta 2 mulai")

	// Monitor memuat waktu dan cara hadir; audit tercatat sekali per peserta; absensi tidak dapat diubah atau dihapus.
	mon := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil)
	expect(t, mon, 200, "monitor")
	methods := map[string]bool{}
	for _, raw := range mon.Body["participants"].([]any) {
		pm := raw.(map[string]any)
		if pm["attendedAt"] == nil {
			t.Fatalf("monitor tanpa waktu hadir: %v", pm)
		}
		methods[pm["attendanceMethod"].(string)] = true
	}
	if !methods["qr"] || !methods["manual"] {
		t.Fatalf("metode hadir: %v", methods)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.attendance'`); n != 2 {
		t.Fatalf("audit absensi = %d", n)
	}
	if _, err := e.pool.Exec(context.Background(), `DELETE FROM exam_attendance`); err == nil {
		t.Fatal("absensi dapat dihapus")
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE exam_attendance SET note = 'ubah'`); err == nil {
		t.Fatal("absensi dapat diubah")
	}

	// Jadwal tanpa kewajiban hadir: peserta langsung bisa mulai.
	expect(t, c3.do("POST", "/exam-invitations/"+openInv+"/start", nil), 201, "jadwal tanpa kewajiban hadir")
}
