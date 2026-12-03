package workflow

import (
	"encoding/json"
	"reflect"
	"testing"
)

func mustRule(t *testing.T, s string) Rule {
	t.Helper()
	var r Rule
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestOrdinalEducation(t *testing.T) {
	f := Facts{"education.level": "S1_D4"}
	cases := map[string]bool{
		`{"field":"education.level","op":"gte","value":"S1_D4"}`:         true,
		`{"field":"education.level","op":"gte","value":"S2"}`:            false,
		`{"field":"education.level","op":"lt","value":"S2"}`:             true,
		`{"field":"education.level","op":"lte","value":"D3"}`:            false,
		`{"field":"education.level","op":"in","value":["D3","S1_D4"]}`:   true,
		`{"field":"education.level","op":"neq","value":"S1_D4"}`:         false,
		`{"field":"education.level","op":"eq","value":"S1_D4"}`:          true,
		`{"field":"education.level","op":"in","value":["SMA_SMK","S3"]}`: false,
	}
	for s, want := range cases {
		r := mustRule(t, s)
		if is := ValidateRule(r); len(is) > 0 {
			t.Fatalf("%s harus valid: %+v", s, is)
		}
		if got := Eval(r, f); got != want {
			t.Errorf("%s = %v, mau %v", s, got, want)
		}
	}
	// Jenjang di luar daftar tidak sah di rule maupun di fakta; fakta kosong tidak memenuhi.
	if is := ValidateRule(mustRule(t, `{"field":"education.level","op":"gte","value":"S1"}`)); len(is) == 0 {
		t.Error("kode jenjang S1 (bukan S1_D4) harus ditolak")
	}
	r := mustRule(t, `{"field":"education.level","op":"gte","value":"SMA_SMK"}`)
	if Eval(r, Facts{"education.level": "Lainnya"}) || Eval(r, Facts{}) {
		t.Error("fakta jenjang tak dikenal atau kosong tidak boleh memenuhi")
	}
}

func TestTextCaseInsensitive(t *testing.T) {
	f := Facts{"candidate.city": "  kota   Bekasi ", "education.major": "Teknik Mesin"}
	cases := map[string]bool{
		`{"field":"candidate.city","op":"eq","value":"Kota Bekasi"}`:                      true,
		`{"field":"candidate.city","op":"in","value":["Kota Bandung","KOTA BEKASI"]}`:     true,
		`{"field":"candidate.city","op":"neq","value":"kota bekasi"}`:                     false,
		`{"field":"candidate.city","op":"eq","value":"Bekasi"}`:                           false,
		`{"field":"education.major","op":"in","value":["teknik mesin","teknik elektro"]}`: true,
	}
	for s, want := range cases {
		r := mustRule(t, s)
		if is := ValidateRule(r); len(is) > 0 {
			t.Fatalf("%s harus valid: %+v", s, is)
		}
		if got := Eval(r, f); got != want {
			t.Errorf("%s = %v, mau %v", s, got, want)
		}
	}
	// neq atas fakta kosong tetap tidak memenuhi (null = tidak memenuhi syarat apa pun).
	if Eval(mustRule(t, `{"field":"candidate.city","op":"neq","value":"Jakarta"}`), Facts{"candidate.city": "  "}) {
		t.Error("domisili kosong tidak boleh memenuhi neq")
	}
	for _, bad := range []string{
		`{"field":"candidate.city","op":"eq","value":"   "}`,
		`{"field":"candidate.city","op":"gte","value":"A"}`,
		`{"field":"candidate.city","op":"in","value":[]}`,
		`{"field":"candidate.city","op":"eq","value":12}`,
	} {
		if is := ValidateRule(mustRule(t, bad)); len(is) == 0 {
			t.Errorf("%s harus ditolak", bad)
		}
	}
}

func TestUnmetAndRuleFields(t *testing.T) {
	r := mustRule(t, `{"all":[
		{"field":"candidate.age","op":"lte","value":30},
		{"field":"education.level","op":"gte","value":"S1_D4"},
		{"any":[{"field":"candidate.city","op":"eq","value":"Bekasi"},{"field":"history.former_employee","op":"eq","value":true}]}
	]}`)
	f := Facts{"candidate.age": float64(31), "education.level": "S2", "candidate.city": "Bogor", "history.former_employee": false}
	got := DescribeUnmet(Unmet(r, f))
	fields := []string{}
	for _, u := range got {
		fields = append(fields, u.Field)
	}
	if !reflect.DeepEqual(fields, []string{"candidate.age", "candidate.city", "history.former_employee"}) {
		t.Fatalf("unmet = %v", fields)
	}
	if got[0].Label != "Usia (tahun)" || got[0].Op != "lte" {
		t.Errorf("label/op salah: %+v", got[0])
	}
	f["candidate.age"], f["candidate.city"] = float64(30), "bekasi"
	if u := Unmet(r, f); u != nil {
		t.Errorf("rule terpenuhi harus tanpa unmet: %+v", u)
	}
	if fs := RuleFields(&r); !reflect.DeepEqual(fs, []string{"candidate.age", "candidate.city", "education.level", "history.former_employee"}) {
		t.Errorf("RuleFields = %v", fs)
	}
}

func TestSummarizeOmitsPersonalValues(t *testing.T) {
	used := mustRule(t, `{"all":[{"field":"candidate.city","op":"eq","value":"Bekasi"},{"field":"job.track","op":"eq","value":"STAFF"}]}`)
	f := Facts{"candidate.city": "Bekasi", "candidate.age": float64(25), "job.track": "STAFF", "assessment.score": float64(80), "lainnya": "x"}
	s := summarize(f, &used)
	b, _ := json.Marshal(s)
	want := `{"assessment.score":80,"job.track":"STAFF","personalFieldsEvaluated":["candidate.city"]}`
	if string(b) != want {
		t.Fatalf("summary = %s, mau %s", b, want)
	}
}

func TestRuleFieldTriggerValidation(t *testing.T) {
	d := DefaultDefinition()
	d.Edges = append(d.Edges, Edge{ID: "x", From: "screening", To: "interview", Trigger: "manual", Label: "langsung",
		When: &Rule{Field: "assessment.score", Op: "gte", Value: float64(80)}})
	if !codes(Validate(d))["rule_field_trigger"] {
		t.Fatal("nilai ujian pada transisi manual harus ditolak")
	}
	d = DefaultDefinition()
	d.Edges = append(d.Edges, Edge{ID: "x", From: "screening", To: "interview", Trigger: "manual", Label: "langsung",
		When: &Rule{All: []Rule{{Field: "education.level", Op: "gte", Value: "S1_D4"}, {Field: "candidate.age", Op: "lte", Value: float64(30)}}}})
	if is := Validate(d); len(is) > 0 {
		t.Fatalf("rule data kandidat pada transisi manual harus sah: %+v", is)
	}
}

func TestSimulateReportsUnmet(t *testing.T) {
	d := DefaultDefinition()
	d.Edges = append(d.Edges, Edge{ID: "x", From: "screening", To: "interview", Trigger: "manual", Label: "langsung",
		When: &Rule{Field: "candidate.age", Op: "lte", Value: float64(30)}})
	out := Simulate(d, []SimStep{{Kind: "manual", To: "interview", Facts: Facts{"candidate.age": float64(35)}}})
	last := out[len(out)-1]
	if last.OK || len(last.Unmet) != 1 || last.Unmet[0].Field != "candidate.age" {
		t.Fatalf("simulasi harus melaporkan syarat usia: %+v", last)
	}
	out = Simulate(d, []SimStep{{Kind: "manual", To: "interview", Facts: Facts{"candidate.age": float64(30)}}})
	if last := out[len(out)-1]; !last.OK || last.Stage != "interview" {
		t.Fatalf("simulasi harus lolos: %+v", last)
	}
}
