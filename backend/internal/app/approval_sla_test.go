package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats/internal/recruitment"
	"ats/internal/workflow"

	"github.com/google/uuid"
)

// Pekerjaan 2-3 (BRD 4.4, K-03, UAT-05/06): delegasi approval, SLA, pengingat dan eskalasi.

// moveToApproval: lamaran di tahap ujian -> interview (hasil ujian) -> persetujuan oleh actor.
func (e *env) moveToApproval(id, actor uuid.UUID) {
	e.t.Helper()
	if _, err := e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: id, Kind: "event", Event: "assessment.released",
		AssessmentKey: "tes-dasar", Facts: workflow.Facts{"assessment.status": "released", "assessment.score": 90.0}, Actor: workflow.Actor{Kind: "system"}}); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: id, Kind: "manual", ToStage: "persetujuan",
		Actor: workflow.Actor{UserID: &actor, Kind: "staff"}}); err != nil {
		e.t.Fatal(err)
	}
}

func delegation(delegate uuid.UUID, scope string, start time.Time, days int) map[string]any {
	return map[string]any{"delegateUserId": delegate, "scopeKind": scope, "startsAt": start, "endsAt": start.Add(time.Duration(days) * 24 * time.Hour),
		"reason": "Cuti tahunan"}
}

func approveBody(c *client, app uuid.UUID, extra map[string]any) map[string]any {
	det := c.do("GET", "/applications/"+app.String(), nil)
	b := map[string]any{"decision": "approve", "comment": "Sesuai kebutuhan lini", "expectedVersion": det.Body["version"]}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func queueIDs(r resp, list string) map[string]map[string]any {
	out := map[string]map[string]any{}
	items, _ := r.Body[list].([]any)
	for _, it := range items {
		m := it.(map[string]any)
		out[m["id"].(string)] = m
	}
	return out
}

func (e *env) sweep(after time.Duration) int {
	e.t.Helper()
	n, err := recruitment.SweepApprovalSLA(context.Background(), e.pool, e.orgID, time.Now().Add(after))
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

// UAT-05: approver cuti mendelegasikan kewenangan; keputusan atas nama sah, tercatat, dan dihitung untuk pemberi.
func TestDelegationOnBehalfApproval(t *testing.T) {
	e := newEnv(t)
	admin, hmID, recID := e.userID("admin@arunika.example"), e.userID("hm.ops@arunika.example"), e.userID("rekruter.ops@arunika.example")
	a := e.appAtExam("deleg.a@contoh.test", "3201014507990401")
	e.moveToApproval(a, admin)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")

	// Tanpa delegasi recruiter tidak memegang approvals.decide.
	expect(t, rec.do("POST", "/applications/"+a.String()+"/approvals", approveBody(rec, a, nil)), 403, "recruiter tanpa delegasi")
	if q := queueIDs(rec.do("GET", "/approvals/queue", nil), "items"); len(q) != 0 {
		t.Fatalf("antrean recruiter harus kosong: %v", q)
	}

	r := hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now(), 3))
	expect(t, r, 201, "HM mendelegasikan ke recruiter")
	delID := idOf(r, "id")

	// Antrean dan detail menampilkan kapasitas "atas nama Bambang Hartono".
	q := queueIDs(rec.do("GET", "/approvals/queue", nil), "items")
	it, ok := q[a.String()]
	if !ok {
		t.Fatalf("lamaran harus ada di antrean penerima delegasi: %v", q)
	}
	caps := it["capacities"].([]any)
	if len(caps) != 1 || caps[0].(map[string]any)["onBehalfOf"] != hmID.String() || caps[0].(map[string]any)["name"] != "Bambang Hartono" {
		t.Fatalf("kapasitas antrean: %v", caps)
	}
	if it["dueAt"] == nil || it["slaHours"] != 48.0 || it["breached"] != false {
		t.Fatalf("SLA bawaan 48 jam: %v", it)
	}
	det := rec.do("GET", "/applications/"+a.String(), nil)
	if c := det.Body["approvalCapacities"].([]any); len(c) != 1 || c[0].(map[string]any)["onBehalfOf"] != hmID.String() {
		t.Fatalf("kapasitas di detail: %s", det.Raw)
	}

	// Sesi recruiter tidak membawa peran hiring_manager (peran sendiri saja), tetapi izinnya bertambah.
	s := rec.do("GET", "/auth/session", nil)
	if strings.Contains(string(s.Raw), `"hiring_manager"`) {
		t.Fatalf("peran delegasi tidak boleh tampil sebagai peran sendiri: %s", s.Raw)
	}

	r = rec.do("POST", "/applications/"+a.String()+"/approvals", approveBody(rec, a, nil))
	expect(t, r, 200, "recruiter menyetujui atas nama HM")
	if r.Body["toStage"] != "diterima" {
		t.Fatalf("hasil: %s", r.Raw)
	}
	if n := e.count(`SELECT count(*) FROM approvals WHERE application_id = $1 AND approver_user_id = $2 AND on_behalf_of_user_id = $3`, a, recID, hmID); n != 1 {
		t.Fatalf("baris approval atas nama: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'application.approval' AND target_id = $1 AND detail->>'onBehalfOf' = $2`, a.String(), hmID.String()); n != 1 {
		t.Fatalf("audit atas nama: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'approval.delegation_created' AND target_id = $1`, delID); n != 1 {
		t.Fatalf("audit delegasi: %d", n)
	}
	// Riwayat approval di detail menyebut atas nama siapa.
	det = hm.do("GET", "/applications/"+a.String(), nil)
	if !strings.Contains(string(det.Raw), `"onBehalfOfName":"Bambang Hartono"`) {
		t.Fatalf("riwayat approval tanpa nama yang diwakili: %s", det.Raw)
	}
	l := hm.do("GET", "/approvals/delegations", nil)
	if items := l.Body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["status"] != "active" {
		t.Fatalf("daftar delegasi HM: %s", l.Raw)
	}
}

func TestDelegationGuards(t *testing.T) {
	e := newEnv(t)
	admin, hmID, recID, hrtiID := e.userID("admin@arunika.example"), e.userID("hm.ops@arunika.example"), e.userID("rekruter.ops@arunika.example"),
		e.userID("hr.ti@arunika.example")
	hm := e.client().mustLogin("hm.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	ad := e.client().mustLogin("admin@arunika.example")
	hrti := e.client().mustLogin("hr.ti@arunika.example")
	hrops := e.client().mustLogin("hr.ops@arunika.example")

	// Validasi dan kewenangan membuat delegasi.
	expectFieldErr(t, hm.do("POST", "/approvals/delegations", delegation(hmID, "application", time.Now(), 3)), "delegateUserId", "ke diri sendiri")
	expectFieldErr(t, hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now(), 91)), "endsAt", "lebih dari 90 hari")
	expectFieldErr(t, hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now().Add(-3*time.Hour), 3)), "startsAt", "mundur")
	expectFieldErr(t, hm.do("POST", "/approvals/delegations", delegation(e.userID("sari.kandidat@contoh.test"), "application", time.Now(), 3)), "delegateUserId", "kandidat")
	// HM tidak memegang requisitions.approve: tidak bisa mendelegasikan persetujuan PTK.
	expectFieldErr(t, hm.do("POST", "/approvals/delegations", delegation(recID, "requisition", time.Now(), 3)), "scopeKind", "tanpa kewenangan PTK")
	// Recruiter tidak punya kewenangan approval sendiri, juga setelah menerima delegasi (tanpa delegasi berantai).
	expect(t, hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now(), 3)), 201, "delegasi aktif HM ke recruiter")
	expectFieldErr(t, rec.do("POST", "/approvals/delegations", delegation(hrtiID, "application", time.Now(), 3)), "scopeKind", "delegasi berantai")
	expect(t, rec.do("GET", "/approvals/delegations?all=true", nil), 403, "daftar semua delegasi tanpa izin")
	b := delegation(hrtiID, "application", time.Now(), 3)
	b["delegatorUserId"] = hmID
	expect(t, rec.do("POST", "/approvals/delegations", b), 403, "atas nama orang lain tanpa izin pengelola")
	// Pengelola organisasi tidak boleh mendelegasikan kepada dirinya sendiri.
	b = delegation(admin, "application", time.Now(), 3)
	b["delegatorUserId"] = hmID
	expectFieldErr(t, ad.do("POST", "/approvals/delegations", b), "delegateUserId", "pengelola ke diri sendiri")
	// Pengelola berlingkup unit (HR OPS) hanya boleh untuk delegasi ber-unit OPS.
	b = delegation(hrtiID, "application", time.Now(), 3)
	b["delegatorUserId"] = hmID
	expect(t, hrops.do("POST", "/approvals/delegations", b), 403, "pengelola unit tanpa unit")
	b["unitCode"] = "OPS"
	r := hrops.do("POST", "/approvals/delegations", b)
	expect(t, r, 201, "pengelola unit OPS atas nama HM")
	unitDel := idOf(r, "id")
	if n := e.count(`SELECT count(*) FROM approval_delegations WHERE id = $1 AND created_by = $2 AND delegator_user_id = $3`, unitDel, e.userID("hr.ops@arunika.example"), hmID); n != 1 {
		t.Fatalf("delegasi oleh pengelola: %d", n)
	}

	// Pencabutan: orang luar 404, pemberi berhasil, ulang 409, efeknya langsung.
	a := e.appAtExam("guard.a@contoh.test", "3201014507990402")
	e.moveToApproval(a, admin)
	delRec := e.scalar(`SELECT id::text FROM approval_delegations WHERE delegate_user_id = $1 AND revoked_at IS NULL`, recID).(string)
	if q := queueIDs(rec.do("GET", "/approvals/queue", nil), "items"); q[a.String()] == nil {
		t.Fatalf("lamaran harus di antrean recruiter sebelum dicabut: %v", q)
	}
	expect(t, rec.do("POST", "/approvals/delegations/"+unitDel+"/revoke", map[string]any{"reason": "Bukan milik saya"}), 404, "cabut delegasi orang lain")
	expect(t, hm.do("POST", "/approvals/delegations/"+delRec+"/revoke", map[string]any{"reason": "Cuti dibatalkan"}), 200, "HM mencabut")
	if r := hm.do("POST", "/approvals/delegations/"+delRec+"/revoke", map[string]any{"reason": "Cuti dibatalkan"}); r.errCode() != "already_revoked" {
		t.Fatalf("cabut ulang: %s", r.Raw)
	}
	expect(t, rec.do("POST", "/applications/"+a.String()+"/approvals", approveBody(rec, a, nil)), 403, "setelah dicabut")

	// Delegasi terjadwal belum berlaku.
	expect(t, hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now().Add(2*time.Hour), 3)), 201, "delegasi terjadwal")
	expect(t, rec.do("POST", "/applications/"+a.String()+"/approvals", approveBody(rec, a, nil)), 403, "sebelum periode mulai")

	// Larangan setuju sendiri berlaku untuk orang yang diwakili: HM memindahkan, penerima delegasinya tidak boleh memutus.
	c := e.appAtExam("guard.c@contoh.test", "3201014507990403")
	e.moveToApproval(c, hmID)
	if q := queueIDs(hrti.do("GET", "/approvals/queue", nil), "items"); q[c.String()] != nil {
		t.Fatalf("lamaran yang dipindahkan pemberi delegasi tidak boleh di antrean: %v", q)
	}
	if r := hrti.do("POST", "/applications/"+c.String()+"/approvals", approveBody(hrti, c, nil)); r.errCode() != "self_approval" {
		t.Fatalf("self approval lewat delegasi: %s", r.Raw)
	}

	// Kuorum per orang yang diwakili: delegator dan delegate tidak bisa sama-sama tercatat.
	seq := e.scalar(`SELECT max(id) FROM transition_history WHERE application_id = $1 AND to_stage = 'persetujuan'`, a).(int64)
	ins := `INSERT INTO approvals (org_id, application_id, stage_key, stage_entry_seq, approver_user_id, decision, on_behalf_of_user_id) VALUES ($1, $2, 'persetujuan', $3, $4, 'approve', $5)`
	if _, err := e.pool.Exec(t.Context(), ins, e.orgID, a, seq, hmID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(t.Context(), ins, e.orgID, a, seq, hrtiID, hmID); err == nil || !strings.Contains(err.Error(), "approvals_principal_unique_idx") {
		t.Fatalf("keputusan ganda untuk orang yang sama harus ditolak: %v", err)
	}
}

// UAT-06 dan K-03: lewat SLA memicu pengingat + eskalasi tepat sekali, tanpa memindahkan lamaran.
func TestApplicationSLASweep(t *testing.T) {
	e := newEnv(t)
	admin, hmID, hropsID := e.userID("admin@arunika.example"), e.userID("hm.ops@arunika.example"), e.userID("hr.ops@arunika.example")
	a := e.appAtExam("sla.a@contoh.test", "3201014507990501")
	e.moveToApproval(a, admin)
	b := e.appAtExam("sla.b@contoh.test", "3201014507990502")
	e.moveToApproval(b, admin)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	expect(t, hm.do("POST", "/applications/"+b.String()+"/approvals", approveBody(hm, b, nil)), 200, "b diputus sebelum SLA")
	transitions := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1`, a)

	if n := e.sweep(0); n != 0 {
		t.Fatalf("belum lewat SLA: %d", n)
	}
	if n := e.sweep(47 * time.Hour); n != 0 {
		t.Fatalf("47 jam belum lewat 48: %d", n)
	}
	if n := e.sweep(49 * time.Hour); n != 1 {
		t.Fatalf("49 jam: hanya lamaran a yang lewat SLA, dapat %d", n)
	}
	if n := e.sweep(49 * time.Hour); n != 0 {
		t.Fatalf("sweep ulang harus idempoten: %d", n)
	}
	// Tidak ada perpindahan otomatis.
	if st := e.scalar(`SELECT status || '/' || stage_key FROM job_applications WHERE id = $1`, a); st != "active/persetujuan" {
		t.Fatalf("lamaran tidak boleh berpindah: %v", st)
	}
	if n := e.count(`SELECT count(*) FROM transition_history WHERE application_id = $1`, a); n != transitions {
		t.Fatalf("transisi bertambah: %d -> %d", transitions, n)
	}
	if n := e.count(`SELECT count(*) FROM approval_sla_breaches WHERE subject_id = $1`, a); n != 1 {
		t.Fatalf("breach a: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM approval_sla_breaches WHERE subject_id = $1`, b); n != 0 {
		t.Fatalf("b sudah diputus, tidak boleh breach: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'approval.sla_breached' AND target_id = $1 AND actor_kind = 'system'`, a.String()); n != 1 {
		t.Fatalf("audit breach: %d", n)
	}
	// Pengingat ke HM (penyetuju lowongan); eskalasi ke HR OPS (unit) dan Super Admin (organisasi).
	recipients := func(topic string) map[string]bool {
		out := map[string]bool{}
		rows, err := e.pool.Query(t.Context(), `SELECT payload->>'userId' FROM outbox WHERE topic = $1 AND aggregate_id = $2`, topic, a.String())
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			_ = rows.Scan(&s)
			out[s] = true
		}
		return out
	}
	if r := recipients("approval.sla_reminder"); len(r) != 1 || !r[hmID.String()] {
		t.Fatalf("penerima pengingat: %v", r)
	}
	if r := recipients("approval.sla_escalated"); len(r) != 2 || !r[hropsID.String()] || !r[admin.String()] {
		t.Fatalf("penerima eskalasi: %v", r)
	}
	e.worker.Drain(context.Background())
	if n := e.count(`SELECT count(*) FROM email_deliveries WHERE template_key IN ('approval_sla_reminder', 'approval_sla_escalated') AND status = 'sent'`); n != 3 {
		t.Fatalf("email SLA terkirim: %d", n)
	}
	// Email staf tanpa nama kandidat; memuat tautan antrean.
	files, _ := filepath.Glob(filepath.Join(e.mailDir, "*"))
	found := 0
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		if !strings.Contains(string(raw), "lewat batas waktu") && !strings.Contains(string(raw), "Eskalasi persetujuan") {
			continue
		}
		found++
		if strings.Contains(string(raw), "Peserta Uji") || !strings.Contains(string(raw), "/staf/persetujuan") {
			t.Fatalf("isi email SLA: %s", raw)
		}
	}
	if found != 3 {
		t.Fatalf("berkas email SLA: %d", found)
	}

	// Antrean: HM melihat a lewat SLA; HR OPS melihatnya di tab eskalasi.
	if it := queueIDs(hm.do("GET", "/approvals/queue", nil), "items")[a.String()]; it == nil || it["breached"] != true {
		t.Fatalf("antrean HM: %v", it)
	}
	hr := e.client().mustLogin("hr.ops@arunika.example")
	hq := hr.do("GET", "/approvals/queue", nil)
	if hq.Body["canEscalation"] != true || queueIDs(hq, "escalated")[a.String()] == nil {
		t.Fatalf("antrean eskalasi HR: %s", hq.Raw)
	}
	if queueIDs(hq, "items")[a.String()] != nil {
		t.Fatalf("HR OPS bukan penyetuju tahap ini: %s", hq.Raw)
	}
	// HR TI (unit lain) tidak menerima eskalasi unit OPS.
	hrti := e.client().mustLogin("hr.ti@arunika.example")
	if q := queueIDs(hrti.do("GET", "/approvals/queue", nil), "escalated"); len(q) != 0 {
		t.Fatalf("eskalasi bocor ke unit lain: %v", q)
	}

	// Pengaturan SLA bawaan 72 jam dan SLA per tahap workflow (versi baru) menimpa bawaan.
	ad := e.client().mustLogin("admin@arunika.example")
	expect(t, ad.do("PUT", "/admin/settings/approval.sla_hours.default", map[string]any{"value": 72, "expectedVersion": 0, "reason": "SLA kebijakan HR"}), 200, "SLA 72")
	c := e.appAtExam("sla.c@contoh.test", "3201014507990503")
	e.moveToApproval(c, admin)
	if n := e.sweep(49 * time.Hour); n != 0 {
		t.Fatalf("SLA 72 jam belum lewat pada 49 jam: %d", n)
	}
	if n := e.sweep(73 * time.Hour); n != 1 {
		t.Fatalf("SLA 72 jam lewat pada 73 jam: %d", n)
	}

	wfID := e.scalar(`SELECT workflow_id::text FROM job_openings WHERE slug = 'operator-produksi-karawang'`).(string)
	wf := ad.do("GET", "/workflows/"+wfID, nil)
	var def workflow.Definition
	raw, _ := json.Marshal(wf.Body["draft"])
	_ = json.Unmarshal(raw, &def)
	for i := range def.Stages {
		if def.Stages[i].Key == "persetujuan" {
			def.Stages[i].Approval.SLAHours = 721
		}
	}
	s := ad.do("PUT", "/workflows/"+wfID+"/draft", map[string]any{"name": wf.Body["name"], "definition": def, "draftRevision": wf.Body["draftRevision"]})
	expect(t, s, 200, "draft SLA tidak sah tetap tersimpan")
	if p := ad.do("POST", "/workflows/"+wfID+"/publish", map[string]any{"draftRevision": s.Body["draftRevision"]}); p.errCode() != "workflow_invalid" {
		t.Fatalf("SLA 721 jam harus ditolak saat publish: %s", p.Raw)
	}
	for i := range def.Stages {
		if def.Stages[i].Key == "persetujuan" {
			def.Stages[i].Approval.SLAHours = 4
		}
	}
	s = ad.do("PUT", "/workflows/"+wfID+"/draft", map[string]any{"name": wf.Body["name"], "definition": def, "draftRevision": s.Body["draftRevision"]})
	expect(t, s, 200, "draft SLA 4 jam")
	expect(t, ad.do("POST", "/workflows/"+wfID+"/publish", map[string]any{"draftRevision": s.Body["draftRevision"], "notes": "SLA 4 jam"}), 201, "publish SLA 4 jam")
	d := e.appAtExam("sla.d@contoh.test", "3201014507990504")
	e.moveToApproval(d, admin)
	if n := e.sweep(5 * time.Hour); n != 1 {
		t.Fatalf("SLA tahap 4 jam lewat pada 5 jam (lamaran versi lama tetap 72): %d", n)
	}
	if n := e.count(`SELECT count(*) FROM approval_sla_breaches WHERE subject_id = $1 AND sla_hours = 4`, d); n != 1 {
		t.Fatalf("breach d dengan SLA tahap: %d", n)
	}
}

// PTK: delegasi persetujuan PTK dan SLA PTK. Pemohon tidak pernah diingatkan atau diwakili.
func TestRequisitionDelegationAndSLA(t *testing.T) {
	e := newEnv(t)
	admin, hmID, hropsID, recID := e.userID("admin@arunika.example"), e.userID("hm.ops@arunika.example"), e.userID("hr.ops@arunika.example"),
		e.userID("rekruter.ops@arunika.example")
	hm := e.client().mustLogin("hm.ops@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	ptk := func(title string) string {
		r := hm.do("POST", "/requisitions", map[string]any{"unitCode": "OPS", "locationCode": "KRW", "title": title, "headcount": 2,
			"employmentType": "contract", "justification": "Uji SLA", "track": "OPERATOR", "jobDescription": "Mengoperasikan dan merawat peralatan sesuai SOP unit.", "qualifications": "Minimal SMA/SMK sederajat.", "contractMonths": 12, "reasonCategory": "penambahan"})
		expect(t, r, 201, "buat PTK")
		id := idOf(r, "id")
		expect(t, hm.do("POST", "/requisitions/"+id+"/submit", map[string]any{"version": 1}), 200, "ajukan PTK")
		return id
	}
	p1 := ptk("PTK SLA satu")
	if n := e.count(`SELECT count(*) FROM requisitions WHERE id = $1 AND submitted_at IS NOT NULL`, p1); n != 1 {
		t.Fatal("submitted_at harus terisi saat diajukan")
	}
	if n := e.sweep(49 * time.Hour); n != 1 {
		t.Fatalf("PTK lewat SLA 48 jam: %d", n)
	}
	if st := e.scalar(`SELECT status FROM requisitions WHERE id = $1`, p1); st != "submitted" {
		t.Fatalf("PTK tidak boleh berubah status: %v", st)
	}
	rem := e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_reminder' AND aggregate_id = $1 AND payload->>'userId' = $2`, p1, hropsID.String())
	remHM := e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_reminder' AND aggregate_id = $1 AND payload->>'userId' = $2`, p1, hmID.String())
	esc := e.count(`SELECT count(*) FROM outbox WHERE topic = 'approval.sla_escalated' AND aggregate_id = $1`, p1)
	if rem != 1 || remHM != 0 || esc != 2 {
		t.Fatalf("penerima PTK: pengingat HR %d, pemohon %d, eskalasi %d", rem, remHM, esc)
	}
	if it := queueIDs(hr.do("GET", "/approvals/queue", nil), "items")[p1]; it == nil || it["kind"] != "requisition" || it["breached"] != true {
		t.Fatalf("antrean PTK HR: %v", it)
	}
	if q := queueIDs(hm.do("GET", "/approvals/queue", nil), "items"); q[p1] != nil {
		t.Fatalf("pemohon tidak boleh melihat PTK-nya sebagai tugas: %v", q)
	}

	// HR OPS cuti: delegasi PTK ke recruiter, recruiter menyetujui atas nama HR OPS.
	expect(t, hr.do("POST", "/approvals/delegations", delegation(recID, "requisition", time.Now(), 5)), 201, "delegasi PTK")
	r := rec.do("POST", "/requisitions/"+p1+"/approve", map[string]any{"version": 2, "note": "Sesuai anggaran"})
	expect(t, r, 200, "recruiter menyetujui PTK atas nama HR")
	if n := e.count(`SELECT count(*) FROM requisitions WHERE id = $1 AND decided_by = $2 AND decided_on_behalf_of = $3`, p1, recID, hropsID); n != 1 {
		t.Fatalf("PTK atas nama: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM audit_logs WHERE action = 'requisition.approve' AND target_id = $1 AND detail->>'onBehalfOf' = $2`, p1, hropsID.String()); n != 1 {
		t.Fatalf("audit PTK atas nama: %d", n)
	}

	// Pemohon PTK yang menerima delegasi tetap tidak boleh menyetujui PTK-nya sendiri.
	p2 := ptk("PTK SLA dua")
	expect(t, hr.do("POST", "/approvals/delegations", delegation(hmID, "requisition", time.Now(), 5)), 201, "delegasi PTK ke pemohon")
	if r := hm.do("POST", "/requisitions/"+p2+"/approve", map[string]any{"version": 2, "note": "Setuju"}); r.errCode() != "self_approval" {
		t.Fatalf("pemohon menyetujui PTK sendiri lewat delegasi: %s", r.Raw)
	}
	// Delegasi lamaran tidak memberi kewenangan PTK.
	expect(t, rec.do("POST", "/requisitions/"+p2+"/approve", map[string]any{"version": 2, "note": "Setuju", "onBehalfOf": admin}), 403, "atas nama orang tanpa delegasi")
}

// Regresi defect QA 2026-12-01 (laporan .data/qa-report-2-3.md): D-02 rincian audit, D-03 canNotifyDecision,
// D-04 kapasitas detail mengikuti aturan setuju-sendiri, D-07 validate menolak tipe salah.
func TestApprovalQADefectRegressions(t *testing.T) {
	e := newEnv(t)
	hmID, hrtiID := e.userID("hm.ops@arunika.example"), e.userID("hr.ti@arunika.example")
	recID := e.userID("rekruter.ops@arunika.example")
	a := e.appAtExam("qa.def@contoh.test", "3201014507990601")
	e.moveToApproval(a, recID)
	hm := e.client().mustLogin("hm.ops@arunika.example")
	rec := e.client().mustLogin("rekruter.ops@arunika.example")
	hrti := e.client().mustLogin("hr.ti@arunika.example")
	expect(t, hm.do("POST", "/approvals/delegations", delegation(hrtiID, "application", time.Now(), 3)), 201, "HM ke HR TI")
	expect(t, hm.do("POST", "/approvals/delegations", delegation(recID, "application", time.Now(), 3)), 201, "HM ke recruiter")
	caps := func(c *client) []any {
		return c.do("GET", "/applications/"+a.String(), nil).Body["approvalCapacities"].([]any)
	}

	// D-04: recruiter yang memindahkan lamaran tidak mendapat kapasitas, walau memegang delegasi HM.
	if n := len(caps(rec)); n != 0 {
		t.Fatalf("pemindah lamaran tidak boleh mendapat kapasitas: %d", n)
	}
	if c := caps(hm); len(c) != 1 || c[0].(map[string]any)["onBehalfOf"] != nil {
		t.Fatalf("HM: kapasitas diri sendiri: %v", c)
	}
	if c := caps(hrti); len(c) != 1 || c[0].(map[string]any)["onBehalfOf"] != hmID.String() {
		t.Fatalf("HR TI: kapasitas atas nama HM: %v", c)
	}
	expect(t, hrti.do("POST", "/applications/"+a.String()+"/approvals", approveBody(hrti, a, nil)), 200, "HR TI menyetujui atas nama HM")

	// D-03: penerima delegasi tanpa izin transisi di scope lamaran tidak ditawari pemberitahuan keputusan.
	if v := hrti.do("GET", "/applications/"+a.String(), nil).Body["canNotifyDecision"]; v != false {
		t.Fatalf("HR TI tidak boleh ditawari pemberitahuan: %v", v)
	}
	if v := rec.do("GET", "/applications/"+a.String(), nil).Body["canNotifyDecision"]; v != true {
		t.Fatalf("recruiter OPS boleh mengirim pemberitahuan: %v", v)
	}

	// D-02: audit persetujuan memuat rincian dan nama; aksi di luar allowlist tidak mengirim detail.
	hr := e.client().mustLogin("hr.ops@arunika.example")
	expect(t, hr.do("POST", "/applications/"+a.String()+"/reveal-identity", map[string]any{"reason": "Verifikasi dokumen kontrak"}), 200, "reveal NIK")
	ad := e.client().mustLogin("admin@arunika.example")
	row := func(action string) map[string]any {
		items := ad.do("GET", "/admin/audit?action="+action, nil).Body["items"].([]any)
		if len(items) == 0 {
			t.Fatalf("audit %s kosong", action)
		}
		return items[0].(map[string]any)
	}
	ap := row("application.approval")
	if ap["onBehalfName"] != "Bambang Hartono" || ap["detail"].(map[string]any)["onBehalfOf"] != hmID.String() {
		t.Fatalf("rincian audit approval: %v", ap)
	}
	dc := row("approval.delegation_created")
	if dc["delegatorName"] != "Bambang Hartono" || dc["detail"] == nil {
		t.Fatalf("rincian audit delegasi: %v", dc)
	}
	if rv := row("identity.reveal"); rv["detail"] != nil || rv["onBehalfName"] != nil {
		t.Fatalf("detail di luar allowlist tidak boleh dikirim: %v", rv)
	}

	// D-07: validate menolak body yang tidak dapat diurai; body kosong memvalidasi draft tersimpan.
	wfID := e.scalar(`SELECT workflow_id::text FROM job_openings WHERE slug = 'operator-produksi-karawang'`).(string)
	wf := ad.do("GET", "/workflows/"+wfID, nil)
	raw, _ := json.Marshal(wf.Body["draft"])
	bad := strings.Replace(string(raw), `"quorum":1`, `"quorum":1,"slaHours":"abc"`, 1)
	r := ad.do("POST", "/workflows/"+wfID+"/validate", json.RawMessage(`{"definition":`+bad+`}`))
	if r.Status != 400 {
		t.Fatalf("validate slaHours teks harus 400: %d %s", r.Status, r.Raw)
	}
	expect(t, ad.do("POST", "/workflows/"+wfID+"/validate", nil), 200, "validate body kosong")
	over := strings.Replace(string(raw), `"quorum":1`, `"quorum":1,"slaHours":721`, 1)
	if r := ad.do("POST", "/workflows/"+wfID+"/validate", json.RawMessage(`{"definition":`+over+`}`)); r.Status != 200 || r.Body["valid"] != false {
		t.Fatalf("validate SLA 721: %s", r.Raw)
	}
}
