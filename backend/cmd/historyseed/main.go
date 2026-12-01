// historyseed membuat data UAT histori NIK (BRD K-11, UAT-13): n kandidat fiktif campuran track dan kategori, lalu
// mengevaluasi lamaran barunya dengan rule yang sama dengan alur melamar dan menulis CSV ekspektasi vs aktual.
// Menolak produksi dan database yang namanya tidak berakhiran _dev, _test, _e2e, _load, atau _uat.
package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"ats/db/sqlc"
	"ats/internal/app"
	"ats/internal/identity"
	"ats/internal/platform"

	"github.com/jackc/pgx/v5"
)

func main() {
	run := flag.String("run", "", "ID run (huruf kecil/angka, 3-20), mis. uat20261201")
	n := flag.Int("n", 500, "jumlah kandidat")
	out := flag.String("out", "", "berkas CSV hasil (wajib)")
	flag.Parse()
	if !regexp.MustCompile(`^[a-z0-9]{3,20}$`).MatchString(*run) || *n < 1 || *n > 5000 || *out == "" {
		fmt.Fprintln(os.Stderr, "pakai: historyseed -run <id> -n 500 -out hasil.csv")
		os.Exit(2)
	}
	cfg, err := platform.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	u, err := url.Parse(cfg.DatabaseURL)
	db := ""
	if err == nil {
		db = strings.TrimPrefix(u.Path, "/")
	}
	okDB := false
	for _, s := range []string{"_dev", "_test", "_e2e", "_load", "_uat"} {
		okDB = okDB || strings.HasSuffix(db, s)
	}
	if cfg.IsProduction() || !okDB {
		fmt.Fprintln(os.Stderr, "historyseed ditolak: hanya non-produksi dan database berakhiran _dev/_test/_e2e/_load/_uat")
		os.Exit(2)
	}
	ctx := context.Background()
	pool, err := platform.NewPool(ctx, cfg.DatabaseURL, 2, "ats-historyseed")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pool.Close()
	org, err := sqlc.New(pool).GetOrganizationBySlug(ctx, cfg.OrgSlug)
	if err != nil {
		fmt.Fprintln(os.Stderr, "organisasi belum ada:", err)
		os.Exit(1)
	}
	keys := identity.Keys{EncKey: cfg.NIKEncKey, EncVersion: cfg.NIKEncKeyVer, IndexKey: cfg.NIKIndexKey, IndexVersion: cfg.NIKIndexKeyVer}
	var rows []app.HistorySeedRow
	err = platform.WithTx(ctx, pool, func(tx pgx.Tx) error {
		var err error
		rows, err = app.SeedHistoryUAT(ctx, tx, keys, org.ID, *run, *n)
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "historyseed gagal:", err)
		os.Exit(1)
	}
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w := csv.NewWriter(f)
	w.Comma = ';'
	_ = w.Write([]string{"no", "email", "nik_4_akhir", "track", "skenario", "ekspektasi", "aktual", "sesuai", "lamaran_id"})
	match := 0
	for _, r := range rows {
		ok := r.Expected == r.Actual
		if ok {
			match++
		}
		_ = w.Write([]string{strconv.Itoa(r.Index), r.Email, r.NIKLast4, r.Track, r.Scenario, r.Expected, r.Actual,
			map[bool]string{true: "ya", false: "TIDAK"}[ok], r.ApplicationID.String()})
	}
	w.Flush()
	_ = f.Close()
	fmt.Printf("historyseed selesai: %d kandidat, %d sesuai ekspektasi, %d tidak sesuai -> %s\n", len(rows), match, len(rows)-match, *out)
	if match != len(rows) {
		os.Exit(1)
	}
}
