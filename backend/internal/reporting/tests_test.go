package reporting

import (
	"strings"
	"testing"
)

func TestPareto(t *testing.T) {
	got := pareto(map[string]int64{"b": 2, "a": 2, "c": 1}, map[string]string{"a": "Paket A"})
	if len(got) != 3 || got[0].Key != "a" || got[0].Label != "Paket A" || got[1].Key != "b" || got[1].Label != "b" || got[2].Key != "c" {
		t.Fatalf("urutan: %+v", got)
	}
	if got[0].Percent != 40 || got[1].Cumulative != 80 || got[2].Cumulative != 100 {
		t.Fatalf("persen: %+v", got)
	}
	if len(pareto(map[string]int64{}, nil)) != 0 {
		t.Fatal("pareto kosong harus kosong")
	}
	// 1 dari 3 = 33,33; dua dari tiga kumulatif 66,67 (setengah ke atas).
	g := pareto(map[string]int64{"x": 1, "y": 1, "z": 1}, nil)
	if g[0].Percent != 33.33 || g[1].Cumulative != 66.67 || g[2].Cumulative != 100 {
		t.Fatalf("pembulatan: %+v", g)
	}
}

func TestBatteryReasons(t *testing.T) {
	got := batteryReasons([]byte(`[{"packageKey":"kraepelin","passed":true},{"packageKey":"logika","passed":false},{"packageKey":"sikap","passed":false}]`))
	if strings.Join(got, ",") != "logika,sikap" {
		t.Fatalf("subtes gagal: %v", got)
	}
	if got := batteryReasons([]byte(`[{"packageKey":"a","passed":true}]`)); len(got) != 1 || got[0] != batteryTotalKey {
		t.Fatalf("total: %v", got)
	}
	if batteryReasons([]byte(`bukan json`)) != nil {
		t.Fatal("JSON rusak harus diabaikan")
	}
}

func TestFinishRow(t *testing.T) {
	r := newRow()
	r.Passed, r.Failed, r.scoreSum, r.scoreN = 2, 1, 200, 3
	finishRow(&r)
	if r.PassPercent == nil || *r.PassPercent != 66.67 || r.AverageScore == nil || *r.AverageScore != 66.67 {
		t.Fatalf("hitungan: %+v", r)
	}
	e := newRow()
	finishRow(&e)
	if e.PassPercent != nil || e.AverageScore != nil {
		t.Fatal("tanpa data persen dan rata-rata harus kosong")
	}
}

func TestPsikotesMetrics(t *testing.T) {
	kind, m := psikotesMetrics([]byte(`{"perColumn":[{"answered":12},{"answered":15}],"speed":13.5,"accuracy":96,"stability":3,"endurance":0.5,"highest":15,"lowest":12,"totalAnswered":27,"totalWrong":1}`))
	if kind != "kraepelin" || m["series"] != "12|15" || m["speed"] != "13,50" || m["stability"] != "3" || m["wrong"] != "1" {
		t.Fatalf("kraepelin: %s %v", kind, m)
	}
	if k, m := psikotesMetrics([]byte(`{"perPage":[],"perMinute":12,"accuracy":100,"totalAnswered":24,"totalWrong":0}`)); k != "ketelitian" || m["perMinute"] != "12,00" {
		t.Fatalf("ketelitian: %s %v", k, m)
	}
	if k, m := psikotesMetrics([]byte(`{"kind":"sikap","dimensions":[],"answered":10,"consistency":null}`)); k != "sikap" || m["consistency"] != "" || m["answered"] != "10" {
		t.Fatalf("sikap: %s %v", k, m)
	}
	for _, raw := range []string{``, `{}`, `[]`, `{"score":5}`} {
		if k, _ := psikotesMetrics([]byte(raw)); k != "" {
			t.Fatalf("%q dikenali sebagai %s", raw, k)
		}
	}
}

func TestTestsCSVSafeCell(t *testing.T) {
	rep := TestReport{Rows: []TestRecapRow{func() TestRecapRow { r := newRow(); r.ScheduleName = "=HYPERLINK(1)"; r.Track = "OPERATOR"; return r }()}}
	rows := testsCSV(rep)
	if rows[1][0] != "'=HYPERLINK(1)" {
		t.Fatalf("sel tidak dinetralkan: %q", rows[1][0])
	}
}
