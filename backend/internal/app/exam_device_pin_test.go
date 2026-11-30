package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Paket 3: kebijakan perangkat per jadwal, event layar penuh, PIN sesi.

const (
	uaDesktop = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	uaPhone   = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36"
)

var (
	hdrDesktop = []string{"X-Exam-Device", "screen=1440;pointer=fine;touch=0", "User-Agent", uaDesktop}
	hdrPhone   = []string{"X-Exam-Device", "screen=390;pointer=coarse;touch=5", "User-Agent", uaPhone}
)

// newSchedule membuat jadwal dari paket seed lewat API HR, sudah dibuka.
func (e *env) newSchedule(hr *client, name, policy string, pinRequired bool) string {
	e.t.Helper()
	r := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "tes-dasar", "name": name,
		"opensAt": time.Now().Add(-time.Hour).UTC(), "closesAt": time.Now().Add(48 * time.Hour).UTC(), "devicePolicy": policy, "pinRequired": pinRequired})
	expect(e.t, r, 201, "buat jadwal "+name)
	if _, leaked := r.Body["pinDigest"]; leaked {
		e.t.Fatalf("digest PIN bocor di respons jadwal: %s", r.Raw)
	}
	return idOf(r, "id")
}

// invited mendaftarkan kandidat di tahap ujian, mengundangnya ke jadwal, dan mengembalikan klien + ID undangan.
func (e *env) invited(hr *client, sid, email, nik string) (*client, string) {
	e.t.Helper()
	appID := e.appAtExam(email, nik)
	r := hr.do("POST", "/exam-schedules/"+sid+"/invitations", map[string]any{"applicationIds": []string{appID.String()}})
	expect(e.t, r, 200, "undang")
	if out := r.Body["results"].([]any)[0].(map[string]any)["outcome"]; out != "invited" {
		e.t.Fatalf("undangan: %v", out)
	}
	c := e.client().mustLogin(email)
	for _, it := range c.do("GET", "/me/exam-invitations", nil).Body["items"].([]any) {
		if m := it.(map[string]any); m["scheduleId"] == sid || e.count(`SELECT count(*) FROM exam_participants WHERE id = $1 AND schedule_id = $2`, m["id"], sid) == 1 {
			return c, m["id"].(string)
		}
	}
	e.t.Fatalf("undangan jadwal %s tidak ditemukan", sid)
	return nil, ""
}

func expectCode(t *testing.T, r resp, status int, code, what string) {
	t.Helper()
	if r.Status != status || r.errCode() != code {
		t.Fatalf("%s: ingin %d %s, dapat %d %s %s", what, status, code, r.Status, r.errCode(), r.Raw)
	}
}

func TestExamDevicePolicy(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")

	// Kebijakan tidak dikenal ditolak 422 (mobile_only sengaja tidak didukung).
	bad := hr.do("POST", "/exam-schedules", map[string]any{"packageKey": "tes-dasar", "name": "Salah", "opensAt": time.Now().UTC(),
		"closesAt": time.Now().Add(time.Hour).UTC(), "devicePolicy": "mobile_only"})
	expect(t, bad, 422, "kebijakan tidak dikenal")
	if fe := bad.Body["error"].(map[string]any)["fieldErrors"].(map[string]any); fe["devicePolicy"] == nil {
		t.Fatalf("fieldErrors devicePolicy: %s", bad.Raw)
	}

	sid := e.newSchedule(hr, "Tes MT Laptop", "desktop_only", false)
	c, inv := e.invited(hr, sid, "perangkat@contoh.test", "3201014507996101")
	pid := uuid.MustParse(inv)

	// 1. Ponsel ditolak dengan instruksi; status tetap invited; tidak ada percobaan; penolakan diaudit tanpa UA mentah.
	r := c.do("POST", "/exam-invitations/"+inv+"/start", nil, hdrPhone...)
	expectCode(t, r, 409, "device_not_allowed", "mulai dari ponsel")
	if msg := r.Body["error"].(map[string]any)["message"].(string); !strings.Contains(msg, "Laptop/PC") || !strings.Contains(msg, "1024") {
		t.Fatalf("pesan instruksi: %q", msg)
	}
	expectCode(t, c.do("POST", "/exam-invitations/"+inv+"/start", nil), 409, "device_not_allowed", "tanpa info perangkat")
	if st := e.scalar(`SELECT status FROM exam_participants WHERE id = $1`, pid); st != "invited" {
		t.Fatalf("status peserta berubah: %v", st)
	}
	if n := e.count(`SELECT count(*) FROM exam_attempts WHERE participant_id = $1`, pid); n != 0 {
		t.Fatalf("percobaan dibuat saat ditolak: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.start_rejected' AND target_id = $1 AND outcome = 'denied'
		AND detail->>'reason' = 'device_mobile' AND detail->>'policy' = 'desktop_only' AND detail->>'device_class' = 'mobile'`, inv); n != 1 {
		t.Fatalf("audit penolakan ponsel: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.start_rejected' AND detail::text LIKE '%Pixel%'`); n != 0 {
		t.Fatal("user-agent mentah tersimpan di audit")
	}

	// 2. Peserta yang sama dari laptop berhasil; jatah tidak terpakai (attempt_no = 1).
	st := c.do("POST", "/exam-invitations/"+inv+"/start", nil, hdrDesktop...)
	expect(t, st, 201, "mulai dari laptop")
	attempt := st.Body["id"].(string)
	if n := e.scalar(`SELECT attempt_no FROM exam_attempts WHERE id = $1`, attempt); n != int32(1) {
		t.Fatalf("attempt_no: %v", n)
	}

	// Membuka percobaan (tombol "Lanjutkan ujian") dan start ulang dari ponsel juga ditolak; dari laptop tetap jalan.
	expectCode(t, c.do("GET", "/exam-attempts/"+attempt, nil, hdrPhone...), 409, "device_not_allowed", "lanjutkan dari ponsel")
	expectCode(t, c.do("POST", "/exam-invitations/"+inv+"/start", nil, hdrPhone...), 409, "device_not_allowed", "start ulang dari ponsel")
	again := c.do("POST", "/exam-invitations/"+inv+"/start", nil, hdrDesktop...)
	expect(t, again, 200, "start ulang dari laptop")
	if again.Body["id"] != attempt {
		t.Fatal("start ulang harus mengembalikan percobaan yang sama")
	}
	expect(t, c.do("GET", "/exam-attempts/"+attempt, nil, hdrDesktop...), 200, "lanjutkan dari laptop")

	// Simpan jawaban tidak diperiksa perangkatnya: jawaban yang sudah dikerjakan tidak pernah ditolak.
	var item string
	var opt string
	for id, oi := range e.oracle(attempt) {
		if oi.Kind != "essay" {
			item, opt = id, oi.Wrong
			break
		}
	}
	expect(t, save(c, attempt, "perangkat-op-1", ans(item, 0, []string{opt}, nil)), 200, "simpan jawaban tanpa header perangkat")

	// 3. Jadwal 'any' (seed) memakai perilaku lama: start tanpa info perangkat dari ponsel tetap berhasil.
	ex := e.startExam("bebas.perangkat@contoh.test", "3201014507996102")
	expect(t, ex.c.do("GET", "/exam-attempts/"+ex.attempt, nil, hdrPhone...), 200, "jadwal any dari ponsel")

	// Digest PIN tidak pernah ada di JSON jadwal (monitor memakai s.*).
	mon := hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil)
	expect(t, mon, 200, "monitor")
	if strings.Contains(string(mon.Raw), "pinDigest") {
		t.Fatal("pinDigest muncul di monitor")
	}
	if mon.Body["schedule"].(map[string]any)["devicePolicy"] != "desktop_only" {
		t.Fatalf("devicePolicy di monitor: %s", mon.Raw)
	}
}

func TestExamFullscreenEvents(t *testing.T) {
	e := newEnv(t)
	ex := e.startExam("layarpenuh@contoh.test", "3201014507996201")
	path := "/exam-attempts/" + ex.attempt + "/activity"
	at := time.Now().UTC().Format(time.RFC3339Nano)
	r := ex.c.do("POST", path, map[string]any{"events": []any{
		map[string]any{"seq": 1, "kind": "fullscreen_enter", "at": at},
		map[string]any{"seq": 2, "kind": "fullscreen_exit", "at": at},
		map[string]any{"seq": 3, "kind": "fullscreen_toggle", "at": at},
	}})
	expect(t, r, 200, "kirim event layar penuh")
	if r.Body["accepted"].(float64) != 2 {
		t.Fatalf("event diterima: %v", r.Body)
	}
	if n := e.count(`SELECT count(*) FROM exam_attempt_events WHERE attempt_id = $1 AND kind = 'fullscreen_toggle'`, ex.attempt); n != 0 {
		t.Fatal("jenis tidak dikenal tersimpan")
	}
	hr := e.client().mustLogin("hr.ops@arunika.example")
	list := hr.do("GET", path, nil)
	expect(t, list, 200, "log perilaku staf")
	kinds := []string{}
	for _, it := range list.Body["items"].([]any) {
		kinds = append(kinds, it.(map[string]any)["kind"].(string))
	}
	if strings.Join(kinds, ",") != "fullscreen_enter,fullscreen_exit" {
		t.Fatalf("log perilaku: %v", kinds)
	}
	for _, p := range hr.do("GET", "/exam-schedules/"+e.scheduleID()+"/monitor", nil).Body["participants"].([]any) {
		if pm := p.(map[string]any); pm["attemptId"] == ex.attempt {
			if pm["activity"].(map[string]any)["fullscreen_exit"].(map[string]any)["count"].(float64) != 1 {
				t.Fatalf("ringkasan monitor: %v", pm["activity"])
			}
			return
		}
	}
	t.Fatal("peserta tidak ada di monitor")
}

func TestExamSessionPIN(t *testing.T) {
	e := newEnv(t)
	hr := e.client().mustLogin("hr.ops@arunika.example")
	sid := e.newSchedule(hr, "Tes Sesi Ber-PIN", "any", true)
	pinPath := "/exam-schedules/" + sid + "/pin"

	// 11. Examiner (punya exams.manage) dan recruiter tidak boleh; jadwal tak dikenal 404; jadwal tanpa PIN 409.
	expect(t, e.client().mustLogin("penguji@arunika.example").do("POST", pinPath, map[string]any{}), 403, "examiner membuat PIN")
	expect(t, e.client().mustLogin("rekruter.ops@arunika.example").do("POST", pinPath, map[string]any{}), 403, "recruiter membuat PIN")
	expect(t, hr.do("POST", "/exam-schedules/"+uuid.NewString()+"/pin", map[string]any{}), 404, "jadwal tak dikenal")
	plain := e.newSchedule(hr, "Tes Tanpa PIN", "any", false)
	expectCode(t, hr.do("POST", "/exam-schedules/"+plain+"/pin", map[string]any{}), 409, "pin_not_required", "jadwal tanpa PIN")
	expectCode(t, hr.do("POST", pinPath+"/extend", map[string]any{"reason": "peserta terlambat"}), 409, "pin_not_issued", "perpanjang sebelum terbit")

	c1, inv1 := e.invited(hr, sid, "pin.satu@contoh.test", "3201014507996301")
	start := func(c *client, inv, pin string) resp {
		var body any
		if pin != "" {
			body = map[string]any{"pin": pin}
		}
		return c.do("POST", "/exam-invitations/"+inv+"/start", body)
	}

	// 7. Tanpa PIN dan sebelum PIN terbit.
	expectCode(t, start(c1, inv1, ""), 409, "pin_required", "start tanpa PIN")
	expectCode(t, start(c1, inv1, "123456"), 409, "pin_invalid", "start sebelum PIN terbit")

	// 6. Terbit PIN: tampil sekali di respons, DB hanya menyimpan HMAC (bukan PIN, bukan sha256 tanpa kunci).
	expect(t, hr.do("POST", pinPath, map[string]any{"minutes": 0}), 201, "minutes 0 memakai bawaan")
	expect(t, hr.do("POST", pinPath, map[string]any{"minutes": 121, "reason": "uji batas atas"}), 422, "masa berlaku > 120")
	iss := hr.do("POST", pinPath, map[string]any{"minutes": 10, "reason": "mulai sesi pagi"})
	expect(t, iss, 201, "terbitkan PIN")
	pin1 := iss.Body["pin"].(string)
	if len(pin1) != 6 {
		t.Fatalf("PIN: %q", pin1)
	}
	dg := e.scalarBytes(`SELECT pin_digest FROM exam_schedules WHERE id = $1`, sid)
	plainDigest := sha256.Sum256([]byte(pin1))
	if len(dg) != 32 || string(dg) == pin1 || string(dg) == string(plainDigest[:]) || strings.Contains(fmt.Sprintf("%x", dg), pin1) {
		t.Fatal("pin_digest bukan HMAC berkunci")
	}
	if n := e.count(`SELECT count(*) FROM exam_schedules WHERE id = $1 AND pin_expires_at BETWEEN now() + interval '9 minutes' AND now() + interval '11 minutes'`, sid); n != 1 {
		t.Fatal("masa berlaku PIN bukan 10 menit")
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.pin_issue' AND target_id = $1 AND detail ? 'pin'`, sid); n != 0 {
		t.Fatal("PIN mentah tercatat di audit")
	}
	if strings.Contains(string(hr.do("GET", "/exam-schedules/"+sid+"/monitor", nil).Raw), pin1) {
		t.Fatal("PIN muncul di monitor")
	}

	// 7. PIN salah dan PIN kedaluwarsa ditolak dengan kode berbeda; status peserta tidak berubah.
	wrong := fmt.Sprintf("%06d", (mustAtoi(t, pin1)+1)%1_000_000)
	expectCode(t, start(c1, inv1, wrong), 409, "pin_invalid", "PIN salah")
	e.execSQL(`UPDATE exam_schedules SET pin_expires_at = now() - interval '1 minute' WHERE id = $1`, sid)
	expectCode(t, start(c1, inv1, pin1), 409, "pin_expired", "PIN kedaluwarsa")
	if n := e.count(`SELECT count(*) FROM exam_attempts a JOIN exam_participants p ON p.id = a.participant_id WHERE p.id = $1`, inv1); n != 0 {
		t.Fatal("percobaan dibuat dengan PIN salah/kedaluwarsa")
	}

	// 9. Perpanjang tanpa alasan 422; dengan alasan berhasil dan diaudit (aktor, alasan, jadwal).
	expect(t, hr.do("POST", pinPath+"/extend", map[string]any{"minutes": 15}), 422, "perpanjang tanpa alasan")
	ext := hr.do("POST", pinPath+"/extend", map[string]any{"minutes": 15, "reason": "peserta gelombang dua terlambat"})
	expect(t, ext, 200, "perpanjang PIN")
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.pin_extend' AND target_type = 'exam_schedule' AND target_id = $1
		AND reason = 'peserta gelombang dua terlambat' AND actor_user_id = $2 AND (detail->>'minutes')::int = 15`, sid, e.userID("hr.ops@arunika.example")); n != 1 {
		t.Fatalf("audit perpanjangan: %d", n)
	}

	// PIN benar setelah diperpanjang: berhasil.
	st := start(c1, inv1, pin1)
	expect(t, st, 201, "PIN benar")
	attempt := st.Body["id"].(string)

	// 10. Percobaan berjalan tidak terpengaruh kedaluwarsa PIN: buka, start ulang tanpa PIN, simpan, kirim.
	e.execSQL(`UPDATE exam_schedules SET pin_expires_at = now() - interval '1 minute' WHERE id = $1`, sid)
	expect(t, c1.do("GET", "/exam-attempts/"+attempt, nil), 200, "buka percobaan setelah PIN kedaluwarsa")
	expect(t, start(c1, inv1, ""), 200, "start ulang tanpa PIN")
	var item, opt string
	for id, oi := range e.oracle(attempt) {
		if oi.Kind != "essay" {
			item, opt = id, oi.Wrong
			break
		}
	}
	sv := save(c1, attempt, "pin-op-1", ans(item, 0, []string{opt}, nil))
	expect(t, sv, 200, "simpan setelah PIN kedaluwarsa")
	expect(t, c1.do("POST", "/exam-attempts/"+attempt+"/submit", map[string]any{"expectedRevision": sv.Body["revision"]}, "Idempotency-Key", "pin-submit-1"),
		200, "kirim setelah PIN kedaluwarsa")

	// 12. Ganti PIN wajib alasan; PIN lama tidak berlaku setelah PIN baru terbit.
	expect(t, hr.do("POST", pinPath, map[string]any{"minutes": 10}), 422, "ganti PIN tanpa alasan")
	iss2 := hr.do("POST", pinPath, map[string]any{"minutes": 10, "reason": "PIN pagi terlihat peserta lain"})
	expect(t, iss2, 201, "ganti PIN")
	pin2 := iss2.Body["pin"].(string)
	c2, inv2 := e.invited(hr, sid, "pin.dua@contoh.test", "3201014507996302")
	if pin2 != pin1 {
		expectCode(t, start(c2, inv2, pin1), 409, "pin_invalid", "PIN lama setelah diganti")
	}
	expect(t, start(c2, inv2, pin2), 201, "PIN baru")
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'exam.pin_issue' AND target_id = $1 AND (detail->>'replaced')::bool
		AND reason = 'PIN pagi terlihat peserta lain'`, sid); n != 1 {
		t.Fatal("audit penggantian PIN")
	}

	// 8. Tebakan PIN berulang dibatasi per peserta; setelah terkunci, PIN benar pun ditolak sampai jendela berakhir.
	c3, inv3 := e.invited(hr, sid, "pin.tiga@contoh.test", "3201014507996303")
	wrong2 := fmt.Sprintf("%06d", (mustAtoi(t, pin2)+1)%1_000_000)
	limited := false
	for range 12 {
		r := start(c3, inv3, wrong2)
		if r.Status == 429 {
			limited = true
			break
		}
		expectCode(t, r, 409, "pin_invalid", "tebakan PIN")
	}
	if !limited {
		t.Fatal("tebakan PIN tidak dibatasi")
	}
	expect(t, start(c3, inv3, pin2), 429, "PIN benar saat terkunci")
	// Peserta lain tidak ikut terkunci.
	c4, inv4 := e.invited(hr, sid, "pin.empat@contoh.test", "3201014507996304")
	expect(t, start(c4, inv4, pin2), 201, "peserta lain tidak terkunci")
}

func (e *env) execSQL(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	n := 0
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		t.Fatal(err)
	}
	return n
}
