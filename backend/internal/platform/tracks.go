package platform

import (
	"context"
	"regexp"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

// TrackCodePattern: pola kode track, sama dengan CHECK tracks.code (migrasi 0040).
var TrackCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,31}$`)

// TrackCodes mengembalikan kode track organisasi (master data, migrasi 0040) urut sort_order.
// activeOnly=true untuk memilih track data baru (PTK, lowongan, workflow, pengumuman, template);
// false untuk filter dan laporan, agar data lama ber-track nonaktif tetap dapat dicari.
func TrackCodes(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, activeOnly bool) ([]string, error) {
	rows, err := q.ListTracks(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, t := range rows {
		if t.Active || !activeOnly {
			out = append(out, t.Code)
		}
	}
	return out, nil
}
