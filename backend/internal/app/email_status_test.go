package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// emailEvents: webhook penyedia email (tanpa cookie, tanpa Origin). auth = nilai header Authorization utuh.
func (e *env) emailEvents(auth string, body any) resp {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/v1/integrations/email-events", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw, Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

func evs(items ...map[string]any) map[string]any { return map[string]any{"events": items} }

// Pekerjaan 2-10 bagian c: status penyedia email, kirim ulang per kandidat, ringkasan per template (BRD 2.5, UAT-11).
func TestEmailDeliveryStatusAndResend(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")

	_, app := e.applyAs("email.status@contoh.test", "3201014507995301", "operator-produksi-karawang")
	uid := e.userID("email.status@contoh.test").String()
	e.registerVerified("email.lain@contoh.test", "Kandidat Lain", "3201014507995302")
	e.worker.Drain(ctx)
	did := e.scalar(`SELECT id::text FROM email_deliveries WHERE template_key = 'application_submitted' AND to_user_id::text = $1`, uid).(string)
	msgID := "<" + e.scalar(`SELECT provider_id FROM email_deliveries WHERE id::text = $1`, did).(string) + "@ats.local>"

	// Token webhook: credentials.manage; prefiks atse_ terpisah dari HRIS (atsh_), saling ditolak.
	expect(t, hr.do("POST", "/admin/email-event-clients", map[string]any{"name": "Penyedia Uji"}), 403, "HR membuat token")
	cl := admin.do("POST", "/admin/email-event-clients", map[string]any{"name": "Penyedia Uji"})
	expect(t, cl, 201, "buat token event email")
	token := cl.Body["token"].(string)
	if !strings.HasPrefix(token, "atse_") {
		t.Fatalf("prefiks token: %s", token[:5])
	}
	hc := admin.do("POST", "/hris/clients", map[string]any{"name": "HRIS Uji"})
	expect(t, hc, 201, "buat token HRIS")
	hris := hc.Body["token"].(string)
	if l := admin.do("GET", "/admin/email-event-clients", nil).Body["items"].([]any); len(l) != 1 {
		t.Fatalf("daftar klien event email bercampur HRIS: %d", len(l))
	}
	ok1 := evs(map[string]any{"eventId": "ev-1", "messageId": msgID, "type": "delivered", "occurredAt": "2026-12-01T08:00:00Z"})
	expectErrCode(t, e.emailEvents("Bearer "+hris, ok1), 401, "integration_unauthorized", "token HRIS ke webhook email")
	expectErrCode(t, e.integ("GET", "/items", token, nil), 401, "integration_unauthorized", "token email ke API HRIS")
	expectErrCode(t, e.emailEvents("", ok1), 401, "integration_unauthorized", "tanpa token")

	// Validasi semua-atau-tidak: satu event salah = 422 tanpa efek.
	bad := evs(map[string]any{"eventId": "ev-1", "messageId": msgID, "type": "delivered"},
		map[string]any{"eventId": "ev-x", "messageId": msgID, "type": "opened"})
	expect(t, e.emailEvents("Bearer "+token, bad), 422, "jenis tidak dikenal")
	if n := e.count(`SELECT count(*) FROM email_delivery_events`); n != 0 {
		t.Fatalf("event tercatat dari kiriman yang ditolak: %d", n)
	}
	r := e.emailEvents("Bearer "+token, ok1)
	expect(t, r, 200, "delivered")
	if r.Body["accepted"] != float64(1) {
		t.Fatalf("hasil webhook: %s", r.Raw)
	}
	// Basic auth (sandi = token), event terlambat deferred tidak menurunkan status, duplikat dan messageId asing dihitung.
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("penyedia:"+token))
	r = e.emailEvents(basic, evs(
		map[string]any{"eventId": "ev-1", "messageId": msgID, "type": "delivered"},
		map[string]any{"eventId": "ev-2", "messageId": msgID, "type": "deferred", "code": "4.4.1"},
		map[string]any{"eventId": "ev-3", "messageId": "<asing@lain.example>", "type": "bounced"}))
	expect(t, r, 200, "basic auth")
	if r.Body["accepted"] != float64(1) || r.Body["duplicate"] != float64(1) || r.Body["unknown"] != float64(1) {
		t.Fatalf("hitungan webhook: %s", r.Raw)
	}
	if s := e.scalar(`SELECT provider_status FROM email_deliveries WHERE id::text = $1`, did); s != "delivered" {
		t.Fatalf("status turun karena deferred terlambat: %v", s)
	}
	// Bounce: teks diagnostik berisi alamat email tidak disimpan, hanya kode status SMTP.
	r = e.emailEvents("Bearer "+token, evs(map[string]any{"eventId": "ev-4", "messageId": msgID, "type": "bounced",
		"code": "550 5.1.1 <email.status@contoh.test>: user unknown"}))
	expect(t, r, 200, "bounced")
	if s := e.scalar(`SELECT provider_status || ' ' || bounce_code FROM email_deliveries WHERE id::text = $1`, did); s != "bounced 5.1.1" {
		t.Fatalf("status bounce: %v", s)
	}
	if n := e.count(`SELECT count(*) FROM email_delivery_events WHERE position('@' in coalesce(code, '')) > 0`); n != 0 {
		t.Fatal("kode event memuat alamat email")
	}

	// Riwayat email di detail lamaran: semua yang bisa membaca lamaran; kirim ulang hanya deliveries.resend.
	base := "/applications/" + app.String() + "/deliveries"
	l := hr.do("GET", base, nil)
	expect(t, l, 200, "riwayat email HR")
	if l.Body["canResend"] != true || strings.Contains(string(l.Raw), "email.status@contoh.test") {
		t.Fatalf("riwayat email: %s", l.Raw)
	}
	if rl := rec.do("GET", base, nil); rl.Status != 200 || rl.Body["canResend"] != false {
		t.Fatalf("riwayat email recruiter: %s", rl.Raw)
	}
	expect(t, rec.do("POST", base+"/"+did+"/resend", nil), 403, "recruiter kirim ulang")
	verify := e.scalar(`SELECT id::text FROM email_deliveries WHERE template_key = 'verify_email' AND to_user_id::text = $1`, uid).(string)
	expectCode(t, hr.do("POST", base+"/"+verify+"/resend", nil), 409, "resend_not_allowed", "template tautan sekali pakai")
	other := e.scalar(`SELECT id::text FROM email_deliveries WHERE to_user_id::text <> $1 AND channel = 'email' LIMIT 1`, uid).(string)
	expect(t, hr.do("POST", base+"/"+other+"/resend", nil), 404, "email kandidat lain lewat lamaran ini")

	inbox := e.count(`SELECT count(*) FROM notifications WHERE user_id::text = $1`, uid)
	expect(t, hr.do("POST", base+"/"+did+"/resend", nil), 202, "kirim ulang")
	expectCode(t, hr.do("POST", base+"/"+did+"/resend", nil), 409, "resend_pending", "kirim ulang ganda sebelum diproses")
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE resend_of::text = $1 AND status = 'sent' AND template_key = 'application_submitted'
		AND resent_by IS NOT NULL AND to_address = 'email.status@contoh.test'`, did); n != 1 {
		t.Fatalf("baris kirim ulang: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE user_id::text = $1`, uid); n != inbox {
		t.Fatalf("inbox tergandakan oleh kirim ulang: %d -> %d", inbox, n)
	}
	// Kirim ulang dari baris kirim ulang tetap merender event asal.
	again := e.scalar(`SELECT id::text FROM email_deliveries WHERE resend_of::text = $1`, did).(string)
	expect(t, admin.do("POST", "/admin/deliveries/"+again+"/resend", nil), 202, "kirim ulang dari Komunikasi")
	e.worker.Drain(ctx)
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE resend_of::text = $1 AND status = 'sent'`, again); n != 1 {
		t.Fatalf("kirim ulang kedua: %d", n)
	}

	// Catat manual (instalasi SMTP biasa): kode tanpa spasi dan tanpa @; complaint menghentikan kirim ulang.
	expect(t, hr.do("POST", "/admin/deliveries/"+did+"/events", map[string]any{"type": "complaint"}), 403, "HR mencatat manual")
	expectFieldErr(t, admin.do("POST", "/admin/deliveries/"+did+"/events", map[string]any{"type": "complaint", "code": "spam x@y"}), "code", "kode berisi spasi dan @")
	expect(t, admin.do("POST", "/admin/deliveries/"+did+"/events", map[string]any{"type": "complaint", "code": "abuse"}), 204, "catat complaint")
	expectCode(t, hr.do("POST", base+"/"+did+"/resend", nil), 409, "complaint_recorded", "kirim ulang ke pelapor spam")
	ev := admin.do("GET", "/admin/deliveries/"+did+"/events", nil)
	expect(t, ev, 200, "rincian event")
	if items := ev.Body["items"].([]any); len(items) != 4 || items[3].(map[string]any)["source"] != "manual" {
		t.Fatalf("rincian event: %s", ev.Raw)
	}

	// Ringkasan per template.
	s := admin.do("GET", "/admin/deliveries/summary?days=30", nil)
	expect(t, s, 200, "ringkasan")
	found := false
	for _, it := range s.Body["items"].([]any) {
		m := it.(map[string]any)
		if m["templateKey"] == "application_submitted" && m["channel"] == "email" {
			found = m["complaint"] == float64(1) && m["resent"] == float64(2) && m["delivered"] == float64(0)
		}
	}
	if !found {
		t.Fatalf("ringkasan: %s", s.Raw)
	}
	expectFieldErr(t, admin.do("GET", "/admin/deliveries/summary?days=0", nil), "days", "rentang salah")

	// Append-only.
	if _, err := e.pool.Exec(ctx, `UPDATE email_delivery_events SET kind = 'delivered'`); err == nil {
		t.Fatal("event penyedia dapat diubah")
	}
	for _, a := range []string{"notify.resend_requested", "notify.provider_status_recorded"} {
		if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = $1`, a); n == 0 {
			t.Fatalf("audit %s tidak ada", a)
		}
	}
}
