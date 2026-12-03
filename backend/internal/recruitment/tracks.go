package recruitment

import (
	"context"

	"ats/db/sqlc"
	"ats/internal/platform"

	"github.com/google/uuid"
)

// Track adalah master data (Pekerjaan 2-9, migrasi 0040). Fungsi validasi murni hanya memeriksa format kode;
// keberadaan di master diperiksa handler lewat trackOK, dan FK (org_id, track) menjadi penjaga terakhir.
var trackCodeRe = platform.TrackCodePattern

const (
	msgTrackUnknown = "Track tidak dikenal."
	msgTrackPick    = "Pilih track yang aktif."
)

// trackOK: kode ada di master organisasi. activeOnly=true untuk data baru (track nonaktif tidak dapat dipilih);
// false untuk filter, agar data lama ber-track nonaktif tetap dapat dicari.
func trackOK(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, code string, activeOnly bool) (bool, error) {
	if !trackCodeRe.MatchString(code) {
		return false, nil
	}
	t, err := q.GetTrack(ctx, sqlc.GetTrackParams{OrgID: orgID, Code: code})
	if platform.IsNoRows(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return t.Active || !activeOnly, nil
}

// formerTrackKnown menambahkan galat affectedTrack bila track eks-karyawan tidak ada di master. Track nonaktif tetap
// sah: data histori boleh merujuk track lama.
func (h *Handler) formerTrackKnown(ctx context.Context, q *sqlc.Queries, v formerParsed, f map[string]string) error {
	if v.track == nil || f["affectedTrack"] != "" {
		return nil
	}
	ok, err := trackOK(ctx, q, h.OrgID, *v.track, false)
	if err != nil {
		return err
	}
	if !ok {
		f["affectedTrack"] = msgTrackUnknown
	}
	return nil
}
