package workflow

import (
	"fmt"
	"slices"
	"strings"

	"ats/internal/platform"
)

// Rule adalah AST deklaratif. Node gabungan memakai All/Any; node daun memakai Field/Op/Value.
// Tidak ada eval, SQL, URL callback, atau scripting.
type Rule struct {
	All   []Rule `json:"all,omitempty"`
	Any   []Rule `json:"any,omitempty"`
	Field string `json:"field,omitempty"`
	Op    string `json:"op,omitempty"`
	Value any    `json:"value,omitempty"`
}

type fieldSpec struct {
	Type   string   `json:"type"` // number | string | bool | ordinal | text
	Values []string `json:"values,omitempty"`
	Label  string   `json:"label"`
	// Personal: nilai fakta ini data pribadi kandidat. Ringkasan di transition_history (tabel bukti yang tidak dapat
	// dianonimkan) hanya mencatat nama field, bukan nilainya.
	Personal bool `json:"personal,omitempty"`
	// Triggers: pemicu transisi yang membawa fakta ini; kosong = semua pemicu. Fakta ujian hanya ada pada event hasil
	// ujian dan hasil persetujuan hanya pada pemicu approval, jadi rule lain yang memakainya tidak pernah terpenuhi.
	Triggers []string `json:"triggers,omitempty"`
}

// Tipe fakta: string = kode tetap (Values, atau pola kode track bila Values kosong), ordinal = kode tetap berurutan (Values dari rendah ke tinggi),
// text = teks bebas dari profil (dibandingkan tanpa membedakan huruf besar/kecil dan spasi berlebih).

// EducationLevels: urutan jenjang untuk fakta education.level. D4 setara S1 (sama dengan syarat pendidikan lowongan).
var EducationLevels = []string{"SMA_SMK", "D3", "S1_D4", "S2", "S3"}

// Fields adalah allowlist field fakta yang boleh dipakai rule.
var Fields = map[string]fieldSpec{
	"assessment.score":          {Type: "number", Label: "Nilai ujian", Triggers: []string{"event"}},
	"assessment.status":         {Type: "string", Values: []string{"pending", "graded", "released"}, Label: "Status hasil ujian", Triggers: []string{"event"}},
	"assessment.passed":         {Type: "bool", Label: "Lulus passing grade", Triggers: []string{"event"}},
	"assessment.pending_manual": {Type: "bool", Label: "Menunggu penilaian manual", Triggers: []string{"event"}},
	"approval.outcome":          {Type: "string", Values: []string{"approved", "rejected"}, Label: "Hasil persetujuan", Triggers: []string{"approval"}},
	// Track = master data organisasi (2-9): Values diisi handler katalog dari tabel tracks; validasi definisi
	// hanya memeriksa pola kode supaya track yang ditambah admin dapat dipakai tanpa rilis baru.
	"job.track":                   {Type: "string", Label: "Track lowongan"},
	"education.level":             {Type: "ordinal", Values: EducationLevels, Label: "Jenjang pendidikan tertinggi", Personal: true},
	"education.gpa":               {Type: "number", Label: "IPK jenjang tertinggi", Personal: true},
	"education.major":             {Type: "text", Label: "Jurusan jenjang tertinggi", Personal: true},
	"education.meets_job_minimum": {Type: "bool", Label: "Memenuhi syarat pendidikan lowongan", Personal: true},
	"candidate.age":               {Type: "number", Label: "Usia (tahun)", Personal: true},
	"candidate.city":              {Type: "text", Label: "Domisili (kota)", Personal: true},
	"candidate.experience_months": {Type: "number", Label: "Lama pengalaman kerja (bulan)", Personal: true},
	"history.category":            {Type: "string", Values: []string{"HIJAU", "KUNING", "MERAH"}, Label: "Kategori histori", Personal: true},
	"history.former_employee":     {Type: "bool", Label: "Eks-karyawan", Personal: true},
	"mcu.fit_status":              {Type: "string", Values: []string{"fit", "fit_restricted", "unfit"}, Label: "Hasil MCU yang berlaku", Personal: true},
	"history.no_show_count":       {Type: "number", Label: "Jumlah no-show dalam masa cooldown", Personal: true},
}

var opsByType = map[string][]string{
	"number":  {"eq", "neq", "gt", "gte", "lt", "lte"},
	"string":  {"eq", "neq", "in"},
	"bool":    {"eq", "neq"},
	"ordinal": {"eq", "neq", "in", "gt", "gte", "lt", "lte"},
	"text":    {"eq", "neq", "in"},
}

// Batas nilai teks bebas pada rule (operator in: per elemen).
const (
	maxTextValue  = 100
	maxListValues = 50
)

// Facts: nilai yang tidak ada diperlakukan null dan tidak memenuhi syarat apa pun.
type Facts map[string]any

func ValidateRule(r Rule) []Issue {
	var out []Issue
	nodes := 0
	var walk func(r Rule, path string, depth int)
	walk = func(r Rule, path string, depth int) {
		nodes++
		if depth > MaxRuleDepth {
			out = append(out, Issue{Path: path, Code: "rule_depth", Message: fmt.Sprintf("Kedalaman syarat maksimal %d.", MaxRuleDepth)})
			return
		}
		kinds := 0
		if len(r.All) > 0 {
			kinds++
		}
		if len(r.Any) > 0 {
			kinds++
		}
		if r.Field != "" {
			kinds++
		}
		if kinds != 1 {
			out = append(out, Issue{Path: path, Code: "rule_shape", Message: "Setiap syarat harus berupa 'all', 'any', atau perbandingan field."})
			return
		}
		for i, c := range r.All {
			walk(c, fmt.Sprintf("%s.all[%d]", path, i), depth+1)
		}
		for i, c := range r.Any {
			walk(c, fmt.Sprintf("%s.any[%d]", path, i), depth+1)
		}
		if r.Field == "" {
			return
		}
		spec, ok := Fields[r.Field]
		if !ok {
			out = append(out, Issue{Path: path + ".field", Code: "rule_field", Message: fmt.Sprintf("Field %q tidak diizinkan.", r.Field)})
			return
		}
		if !slices.Contains(opsByType[spec.Type], r.Op) {
			out = append(out, Issue{Path: path + ".op", Code: "rule_op", Message: fmt.Sprintf("Operator %q tidak berlaku untuk %s.", r.Op, r.Field)})
			return
		}
		if !valueMatches(spec, r.Op, r.Value) {
			out = append(out, Issue{Path: path + ".value", Code: "rule_value", Message: fmt.Sprintf("Nilai untuk %s tidak sesuai tipe %s.", r.Field, spec.Type)})
		}
	}
	walk(r, "", 1)
	if nodes > MaxRuleNodes {
		out = append(out, Issue{Path: "", Code: "rule_size", Message: fmt.Sprintf("Syarat maksimal %d node.", MaxRuleNodes)})
	}
	return out
}

func valueMatches(spec fieldSpec, op string, v any) bool {
	switch spec.Type {
	case "number":
		_, ok := toFloat(v)
		return ok
	case "bool":
		_, ok := v.(bool)
		return ok
	case "string", "ordinal", "text":
		check := func(s any) bool {
			str, ok := s.(string)
			if !ok {
				return false
			}
			if spec.Type == "text" {
				n := NormalizeText(str)
				return n != "" && len([]rune(n)) <= maxTextValue
			}
			if spec.Type == "string" && len(spec.Values) == 0 {
				return platform.TrackCodePattern.MatchString(str)
			}
			return slices.Contains(spec.Values, str)
		}
		if op == "in" {
			arr, ok := v.([]any)
			if !ok || len(arr) == 0 || len(arr) > maxListValues {
				return false
			}
			for _, x := range arr {
				if !check(x) {
					return false
				}
			}
			return true
		}
		return check(v)
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

// Eval mengevaluasi rule terhadap fakta. Fakta null/absen = tidak memenuhi syarat.
func Eval(r Rule, f Facts) bool {
	if len(r.All) > 0 {
		for _, c := range r.All {
			if !Eval(c, f) {
				return false
			}
		}
		return true
	}
	if len(r.Any) > 0 {
		for _, c := range r.Any {
			if Eval(c, f) {
				return true
			}
		}
		return false
	}
	v, ok := f[r.Field]
	if !ok || v == nil {
		return false
	}
	switch Fields[r.Field].Type {
	case "number":
		a, ok1 := toFloat(v)
		b, ok2 := toFloat(r.Value)
		if !ok1 || !ok2 {
			return false
		}
		switch r.Op {
		case "eq":
			return a == b
		case "neq":
			return a != b
		case "gt":
			return a > b
		case "gte":
			return a >= b
		case "lt":
			return a < b
		case "lte":
			return a <= b
		}
	case "ordinal":
		s, ok := v.(string)
		if !ok {
			return false
		}
		vals := Fields[r.Field].Values
		a := slices.Index(vals, s)
		if a < 0 {
			return false
		}
		if r.Op == "in" {
			arr, _ := r.Value.([]any)
			return slices.Contains(arr, any(s))
		}
		want, _ := r.Value.(string)
		b := slices.Index(vals, want)
		if b < 0 {
			return false
		}
		switch r.Op {
		case "eq":
			return a == b
		case "neq":
			return a != b
		case "gt":
			return a > b
		case "gte":
			return a >= b
		case "lt":
			return a < b
		case "lte":
			return a <= b
		}
	case "text":
		s, ok := v.(string)
		if !ok {
			return false
		}
		s = NormalizeText(s)
		if s == "" {
			return false
		}
		switch r.Op {
		case "eq", "neq":
			want, _ := r.Value.(string)
			return (s == NormalizeText(want)) == (r.Op == "eq")
		case "in":
			arr, _ := r.Value.([]any)
			for _, x := range arr {
				if w, ok := x.(string); ok && NormalizeText(w) == s {
					return true
				}
			}
			return false
		}
	case "string":
		s, ok := v.(string)
		if !ok {
			return false
		}
		switch r.Op {
		case "eq":
			return s == r.Value
		case "neq":
			return s != r.Value
		case "in":
			arr, _ := r.Value.([]any)
			for _, x := range arr {
				if x == s {
					return true
				}
			}
			return false
		}
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return false
		}
		switch r.Op {
		case "eq":
			return b == r.Value
		case "neq":
			return b != r.Value
		}
	}
	return false
}

// NormalizeText: huruf kecil, spasi di tepi dibuang, spasi berurutan menjadi satu. Dipakai untuk fakta bertipe text.
func NormalizeText(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// Unmet mengembalikan perbandingan (daun) yang tidak terpenuhi dan membuat rule gagal. Untuk "all" hanya anak yang gagal;
// untuk "any" yang gagal, semua cabangnya. Rule yang terpenuhi mengembalikan nil.
func Unmet(r Rule, f Facts) []Rule {
	if Eval(r, f) {
		return nil
	}
	if r.Field != "" {
		return []Rule{r}
	}
	var out []Rule
	for _, c := range append(append([]Rule{}, r.All...), r.Any...) {
		out = append(out, Unmet(c, f)...)
	}
	return out
}

// RuleFields mengembalikan nama field yang dipakai rule (terurut, tanpa duplikat).
func RuleFields(r *Rule) []string {
	if r == nil {
		return nil
	}
	seen := map[string]bool{}
	var walk func(r Rule)
	walk = func(r Rule) {
		if r.Field != "" {
			seen[r.Field] = true
		}
		for _, c := range r.All {
			walk(c)
		}
		for _, c := range r.Any {
			walk(c)
		}
	}
	walk(*r)
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Decide memilih edge pertama yang syaratnya terpenuhi, lalu default. Dipakai engine dan simulasi.
func Decide(d *Definition, from, trigger, event string, f Facts) (*Edge, string) {
	evals := 0
	for _, e := range d.OutEdges(from, trigger) {
		if event != "" && e.Event != event {
			continue
		}
		evals++
		if evals > MaxEvalsPerEvent {
			return nil, "batas evaluasi tercapai"
		}
		if e.Default {
			e := e
			return &e, "default"
		}
		if e.When == nil || Eval(*e.When, f) {
			e := e
			return &e, "rule"
		}
	}
	return nil, "tidak ada transisi yang memenuhi syarat"
}
