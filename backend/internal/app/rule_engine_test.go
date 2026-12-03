package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"ats/db/sqlc"
	"ats/internal/platform"
	"ats/internal/recruitment"
	"ats/internal/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pekerjaan 2-8 (BRD K-01, 8.4): rule workflow memakai data kandidat (snapshot profil saat melamar), lowongan, dan
// histori. Syarat yang gagal dijelaskan per butir; bukti transisi tidak menyimpan nilai data pribadi.

// birthForAge: tanggal lahir yang memberi usia penuh n tahun hari ini (zona waktu organisasi seed Asia/Jakarta).
func birthForAge(n int) string {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return time.Now().In(loc).AddDate(-n, 0, -1).Format("2006-01-02")
}

// setProfile mengganti tanggal lahir, kota, dan riwayat pendidikan kandidat.
func setProfile(t *testing.T, c *client, birth, city string, edu []any) {
	t.Helper()
	p := c.do("GET", "/me/profile", nil)
	prof := completeProfile("Pelamar Rule", city, int(p.Body["version"].(float64)))
	prof["birthDate"] = birth
	if edu != nil {
		prof["education"] = edu
	}
	expect(t, c.do("PUT", "/me/profile", prof), 200, "ubah profil")
}

func (e *env) execWithFacts(cmd workflow.Command) (workflow.Result, error) {
	cmd.LoadFacts = recruitment.RuleFacts
	return e.exec(cmd)
}

func TestRuleEngineCandidateFacts(t *testing.T) {
	e := newEnv(t)
	admin := e.client().mustLogin("admin@arunika.example")
	hr := e.client().mustLogin("hr.ops@arunika.example")
	wfID := fmt.Sprint(uuid.UUID(e.scalar(`SELECT workflow_id FROM job_openings WHERE slug = 'operator-produksi-karawang'`).([16]byte)))

	// Katalog field untuk editor: label, tipe, urutan jenjang, penanda data pribadi, dan pemicu yang membawa fakta.
	g := admin.do("GET", "/workflows/"+wfID, nil)
	expect(t, g, 200, "detail workflow")
	fields := g.Body["catalog"].(map[string]any)["fields"].(map[string]any)
	lvl := fields["education.level"].(map[string]any)
	if lvl["type"] != "ordinal" || lvl["label"] != "Jenjang pendidikan tertinggi" || lvl["personal"] != true || len(lvl["values"].([]any)) != 5 {
		t.Fatalf("katalog education.level: %v", lvl)
	}
	if fmt.Sprint(fields["assessment.score"].(map[string]any)["triggers"]) != "[event]" {
		t.Fatalf("assessment.score hanya untuk event: %v", fields["assessment.score"])
	}
	ops := g.Body["catalog"].(map[string]any)["ops"].(map[string]any)
	if fmt.Sprint(ops["text"]) != "[eq neq in]" {
		t.Fatalf("operator text: %v", ops["text"])
	}

	// Nilai ujian pada transisi manual tidak pernah terisi: ditolak validasi.
	bad := workflow.DefaultDefinition()
	bad.Edges[0].When = &workflow.Rule{Field: "assessment.score", Op: "gte", Value: float64(70)}
	sim := admin.do("POST", "/workflows/"+wfID+"/simulate", map[string]any{"definition": bad, "steps": []any{}})
	expectErrCode(t, sim, 409, "workflow_invalid", "nilai ujian di transisi manual")
	if !strings.Contains(string(sim.Raw), "rule_field_trigger") {
		t.Fatalf("kode temuan rule_field_trigger: %s", sim.Raw)
	}

	// Workflow baru: lolos screening butuh SMA/SMK ke atas, usia <= 30, domisili Karawang atau Kota Bekasi. Hasil ujian
	// lulus dengan pendidikan D3 ke atas langsung interview; lulus dengan pendidikan di bawahnya ditinjau manual.
	def := workflow.DefaultDefinition()
	def.Edges[0].When = &workflow.Rule{All: []workflow.Rule{
		{Field: "education.level", Op: "gte", Value: "SMA_SMK"},
		{Field: "candidate.age", Op: "lte", Value: float64(30)},
		{Field: "candidate.city", Op: "in", Value: []any{"Karawang", "Kota Bekasi"}},
	}}
	passed := def.Edges[1].When
	def.Edges[1].When = &workflow.Rule{All: []workflow.Rule{*passed, {Field: "education.level", Op: "gte", Value: "D3"}}}
	def.Edges = append(def.Edges, workflow.Edge{ID: "e2b", From: "ujian", To: "review", Order: 2, Trigger: "event",
		Event: "assessment.released", When: passed, Label: "Lulus, pendidikan di bawah D3"})
	for i := range def.Edges {
		switch def.Edges[i].ID {
		case "e3":
			def.Edges[i].Order = 3
		case "e4":
			def.Edges[i].Order = 4
		}
	}

	// Simulasi memakai evaluator yang sama dan menunjukkan syarat yang gagal tanpa lamaran nyata.
	sim = admin.do("POST", "/workflows/"+wfID+"/simulate", map[string]any{"definition": def, "steps": []any{
		map[string]any{"kind": "manual", "to": "ujian", "facts": map[string]any{"education.level": "S1_D4", "candidate.age": 34, "candidate.city": "kota bekasi"}},
	}})
	expect(t, sim, 200, "simulasi")
	steps := sim.Body["steps"].([]any)
	last := steps[len(steps)-1].(map[string]any)
	if last["ok"] != false || !strings.Contains(fmt.Sprint(last["unmet"]), "candidate.age") || strings.Contains(fmt.Sprint(last["unmet"]), "candidate.city") {
		t.Fatalf("simulasi harus gagal hanya karena usia: %v", last)
	}

	s := admin.do("PUT", "/workflows/"+wfID+"/draft", map[string]any{"name": g.Body["name"], "definition": def, "draftRevision": g.Body["draftRevision"]})
	expect(t, s, 200, "simpan draft")
	if n := len(s.Body["issues"].([]any)); n != 0 {
		t.Fatalf("draft harus valid: %s", s.Raw)
	}
	expect(t, admin.do("POST", "/workflows/"+wfID+"/publish", map[string]any{"draftRevision": s.Body["draftRevision"], "notes": "Syarat data kandidat"}), 201, "terbit")

	// A: memenuhi (kota dengan huruf/spasi berbeda tetap cocok).
	candA := e.registerVerified("rule.a@contoh.test", "Rule A", "3201014507990801")
	setProfile(t, candA, birthForAge(25), "  karawang ", nil)
	appA := uuid.MustParse(idOf(candA.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId"))
	expect(t, e.moveTo(t, hr, appA, "ujian"), 200, "A lolos screening")
	var sum map[string]any
	if err := json.Unmarshal(e.scalarBytes(`SELECT input_summary FROM transition_history WHERE application_id = $1 AND to_stage = 'ujian'`, appA), &sum); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(sum)
	if fmt.Sprint(sum["personalFieldsEvaluated"]) != "[candidate.age candidate.city education.level]" || sum["job.track"] == nil ||
		strings.Contains(strings.ToLower(string(raw)), "karawang") || strings.Contains(string(raw), "candidate.age\":") {
		t.Fatalf("ringkasan bukti tanpa nilai pribadi: %s", raw)
	}

	// B: usia 35 saat melamar; mengubah profil sesudah melamar tidak mengubah fakta (snapshot).
	candB := e.registerVerified("rule.b@contoh.test", "Rule B", "3201014507990802")
	setProfile(t, candB, birthForAge(35), "Karawang", nil)
	appB := uuid.MustParse(idOf(candB.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId"))
	r := e.moveTo(t, hr, appB, "ujian")
	expectErrCode(t, r, 409, "guard_failed", "B usia di atas syarat")
	unmet := r.Body["error"].(map[string]any)["details"].(map[string]any)["unmet"].([]any)
	if len(unmet) != 1 {
		t.Fatalf("satu syarat gagal: %s", r.Raw)
	}
	u := unmet[0].(map[string]any)
	if u["field"] != "candidate.age" || u["label"] != "Usia (tahun)" || u["op"] != "lte" || u["value"] != float64(30) {
		t.Fatalf("rincian syarat: %v", u)
	}
	if strings.Contains(string(r.Raw), "35") {
		t.Fatalf("galat tidak boleh memuat nilai data kandidat: %s", r.Raw)
	}
	setProfile(t, candB, birthForAge(25), "Karawang", nil)
	expectErrCode(t, e.moveTo(t, hr, appB, "ujian"), 409, "guard_failed", "B sesudah profil diubah (snapshot tetap)")

	// C: domisili di luar daftar dan pendidikan "Lainnya" (tidak diakui): dua syarat gagal.
	candC := e.registerVerified("rule.c@contoh.test", "Rule C", "3201014507990803")
	setProfile(t, candC, birthForAge(22), "Kota Bandung", []any{map[string]any{"level": "Lainnya", "institution": "Kursus Las Karawang", "major": "Las"}})
	appC := uuid.MustParse(idOf(candC.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId"))
	r = e.moveTo(t, hr, appC, "ujian")
	expectErrCode(t, r, 409, "guard_failed", "C dua syarat")
	if got := fmt.Sprint(r.Body["error"].(map[string]any)["details"]); !strings.Contains(got, "education.level") || !strings.Contains(got, "candidate.city") {
		t.Fatalf("C: %s", r.Raw)
	}

	// Fakta lengkap A dibaca langsung: lowongan, pendidikan, histori.
	var facts workflow.Facts
	if err := platform.WithTx(context.Background(), e.pool, func(tx pgx.Tx) error {
		var err error
		facts, err = recruitment.RuleFacts(context.Background(), sqlc.New(tx), appA)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"education.level": "SMA_SMK", "education.major": "Mekatronika", "candidate.age": float64(25),
		"education.meets_job_minimum": true, "history.category": "HIJAU", "history.former_employee": false, "history.no_show_count": float64(0)}
	for k, v := range want {
		if facts[k] != v {
			t.Errorf("fakta %s = %v, mau %v", k, facts[k], v)
		}
	}
	if _, ok := facts["candidate.experience_months"]; ok {
		t.Error("tanpa pengalaman kerja, fakta lama pengalaman harus kosong")
	}

	// Event hasil ujian bercabang menurut pendidikan: A (SMK) lulus -> review; D (D3) lulus -> interview.
	res, err := e.execWithFacts(workflow.Command{ExecutionID: uuid.New(), ApplicationID: appA, Kind: "event", Event: "assessment.released",
		AssessmentKey: "tes-dasar", Facts: workflow.Facts{"assessment.status": "released", "assessment.score": 90.0}, Actor: workflow.Actor{Kind: "system"}})
	if err != nil || res.ToStage != "review" {
		t.Fatalf("A ke review: %+v %v", res, err)
	}
	candD := e.registerVerified("rule.d@contoh.test", "Rule D", "3201014507990804")
	setProfile(t, candD, birthForAge(28), "Kota Bekasi", []any{map[string]any{"level": "D3", "institution": "Politeknik Karawang", "major": "Teknik Mesin", "startYear": 2016, "endYear": 2019}})
	appD := uuid.MustParse(idOf(candD.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId"))
	expect(t, e.moveTo(t, hr, appD, "ujian"), 200, "D lolos screening")
	res, err = e.execWithFacts(workflow.Command{ExecutionID: uuid.New(), ApplicationID: appD, Kind: "event", Event: "assessment.released",
		AssessmentKey: "tes-dasar", Facts: workflow.Facts{"assessment.status": "released", "assessment.score": 90.0}, Actor: workflow.Actor{Kind: "system"}})
	if err != nil || res.ToStage != "interview" {
		t.Fatalf("D ke interview: %+v %v", res, err)
	}
	// Tanpa pemuat fakta (binary lama / caller lama): syarat pendidikan tidak terpenuhi, jatuh ke cabang berikutnya.
	candE := e.registerVerified("rule.e@contoh.test", "Rule E", "3201014507990805")
	setProfile(t, candE, birthForAge(28), "Karawang", []any{map[string]any{"level": "S1", "institution": "Universitas Karawang", "major": "Teknik Industri", "startYear": 2015, "endYear": 2019, "gpa": 3.2}})
	appE := uuid.MustParse(idOf(candE.do("POST", "/jobs/operator-produksi-karawang/apply", nil), "applicationId"))
	expect(t, e.moveTo(t, hr, appE, "ujian"), 200, "E lolos screening")
	res, err = e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: appE, Kind: "event", Event: "assessment.released",
		AssessmentKey: "tes-dasar", Facts: workflow.Facts{"assessment.status": "released", "assessment.score": 90.0}, Actor: workflow.Actor{Kind: "system"}})
	if err != nil || res.ToStage != "review" {
		t.Fatalf("tanpa fakta kandidat harus aman ke review: %+v %v", res, err)
	}
}
