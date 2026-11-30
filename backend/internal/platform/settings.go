package platform

import (
	"context"
	"encoding/json"

	"ats/db/sqlc"

	"github.com/google/uuid"
)

// EffectiveSetting membaca nilai pengaturan yang berlaku sekarang ke dst: versi terbaru dari riwayat yang waktu
// berlakunya sudah tiba (jam database). Mengembalikan versi, atau 0 bila belum pernah diatur atau nilainya tidak
// dapat dibaca (caller memakai nilai bawaan). Perubahan terjadwal tidak berlaku sebelum waktunya.
func EffectiveSetting(ctx context.Context, q *sqlc.Queries, orgID uuid.UUID, key string, dst any) (int32, error) {
	s, err := q.GetEffectiveSetting(ctx, sqlc.GetEffectiveSettingParams{OrgID: orgID, Key: key})
	if IsNoRows(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if json.Unmarshal(s.Value, dst) != nil {
		return 0, nil
	}
	return s.Version, nil
}
