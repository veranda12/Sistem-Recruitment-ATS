package app

import (
	"testing"

	"ats/internal/workflow"

	"github.com/google/uuid"
)

// Regresi: dialog "Undang peserta" memfilter kunci tahap "ujian", padahal workflow track memakai kunci "tes_kompetensi"
// (tipe assessment) sehingga pelamar track Staff/Operator/MT tidak pernah muncul. Filter kini menurut jenis tahap.
func TestInviteListsAssessmentStageOfTrackWorkflow(t *testing.T) {
	e := newEnv(t)
	hr, sid := e.ketelitianPackage("uat-undang", 20, 60, 5, 0)
	reqID := requisitionDisetujui(t, e, "STAFF", 2)
	slug := lowonganTerbit(t, hr, reqID, "undang-staf", map[string]any{"workflowKey": "track-staff"})

	c := e.registerVerified("undang1@contoh.test", "Pelamar Staf", "3201014507998061")
	ap := c.do("POST", "/jobs/"+slug+"/apply", nil)
	expect(t, ap, 201, "melamar lowongan track Staff")
	app := idOf(ap, "applicationId")
	inList := func(q string) bool {
		for _, raw := range hr.do("GET", "/applications?"+q, nil).Body["items"].([]any) {
			if raw.(map[string]any)["id"] == app {
				return true
			}
		}
		return false
	}

	// Masih di tahap pertama (screening): belum layak diundang ujian.
	if inList("stageType=assessment&status=active") {
		t.Fatal("lamaran di tahap screening muncul sebagai tahap assessment")
	}

	rec := e.userID("rekruter.ops@arunika.example")
	if _, err := e.exec(workflow.Command{ExecutionID: uuid.New(), ApplicationID: uuid.MustParse(app), Kind: "manual", ToStage: "tes_kompetensi",
		Actor: workflow.Actor{UserID: &rec, Kind: "staff"}}); err != nil {
		t.Fatal(err)
	}
	if !inList("stageType=assessment&status=active") {
		t.Fatal("lamaran di tahap Tes Kompetensi (assessment) tidak muncul untuk undangan ujian")
	}
	if inList("stage=ujian&status=active") {
		t.Fatal("kunci tahap ujian seharusnya tidak mencakup workflow track (alasan filter jenis tahap)")
	}
	if inList("stageType=interview&status=active") {
		t.Fatal("filter jenis tahap tidak membedakan tipe")
	}
	expect(t, hr.do("GET", "/applications?stageType=bukan-tipe", nil), 422, "jenis tahap tidak dikenal")

	r := hr.do("POST", "/exam-schedules/"+sid+"/invitations", map[string]any{"applicationIds": []string{app}})
	expect(t, r, 200, "undang")
	if out := r.Body["results"].([]any)[0].(map[string]any)["outcome"]; out != "invited" {
		t.Fatalf("undangan pelamar track Staff: %v", out)
	}
}
