package privacy

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// exportSections: data milik kandidat dalam berkas ekspor permintaan akses. Rahasia (hash sandi, NIK terenkripsi,
// token) tidak disertakan; NIK hanya 4 digit terakhir.
var exportSections = []struct{ name, sql string }{
	{"akun", `SELECT email, display_name, created_at, email_verified_at, status, anonymized_at, frozen_at FROM users WHERE id = $1`},
	{"profil", `SELECT full_name, phone, birth_date, city, address, summary, contact_email, whatsapp_opt_in_at, updated_at FROM candidate_profiles WHERE user_id = $1`},
	{"identitas", `SELECT '************' || nik_last4 AS nik, created_at FROM candidate_identities WHERE user_id = $1`},
	{"pendidikan", `SELECT * FROM education WHERE user_id = $1`},
	{"pengalaman", `SELECT * FROM experiences WHERE user_id = $1`},
	{"sertifikasi", `SELECT * FROM certifications WHERE user_id = $1`},
	{"keahlian", `SELECT name FROM candidate_skills WHERE user_id = $1`},
	{"bahasa", `SELECT * FROM candidate_languages WHERE user_id = $1`},
	{"tautan", `SELECT * FROM candidate_links WHERE user_id = $1`},
	{"proyek", `SELECT * FROM candidate_projects WHERE user_id = $1`},
	{"dokumen", `SELECT kind, file_name, content_type, size_bytes, scan_status, created_at, deleted_at FROM documents WHERE owner_user_id = $1`},
	{"lamaran", `SELECT a.id, j.title AS lowongan, a.status, a.stage_key AS tahap, a.applied_at, a.updated_at
	             FROM job_applications a JOIN job_openings j ON j.id = a.job_id WHERE a.candidate_user_id = $1`},
	{"mcu", `SELECT m.application_id, m.kind, m.clinic_name, m.clinic_city, m.scheduled_at, m.status, m.fit_status, m.restriction_summary,
	          m.examined_on, m.result_valid_until FROM mcu_referrals m JOIN job_applications a ON a.id = m.application_id WHERE a.candidate_user_id = $1`},
	{"offer", `SELECT o.application_id, o.number, o.status, o.contract_type, o.contract_months, o.join_date, o.end_date, o.respond_by,
	            o.terms, o.issued_at, o.responded_at, o.decline_reason, o.signed_on
	            FROM offers o JOIN job_applications a ON a.id = o.application_id WHERE a.candidate_user_id = $1 AND o.issued_at IS NOT NULL`},
	{"onboarding", `SELECT p.application_id, p.bank_name, p.bank_account_holder, '****' || p.bank_account_last4 AS rekening,
	                 '****' || p.bpjs_tk_last4 AS bpjs_tk, '****' || p.bpjs_kes_last4 AS bpjs_kes, '****' || p.npwp_last4 AS npwp,
	                 p.uniform_size, p.shoe_size, p.emergency_name, p.emergency_relation, p.emergency_phone, p.updated_at
	                 FROM onboarding_profiles p JOIN job_applications a ON a.id = p.application_id WHERE a.candidate_user_id = $1`},
	{"migrasi_hris", `SELECT x.application_id, b.number AS batch, x.status, x.employee_id, x.result_at, x.cancelled_at
	                  FROM hris_items x JOIN hris_batches b ON b.id = x.batch_id JOIN job_applications a ON a.id = x.application_id
	                  WHERE a.candidate_user_id = $1`},
	{"riwayat_tahap", `SELECT t.application_id, t.from_stage, t.to_stage, t.to_status, t.trigger, t.created_at
	                   FROM transition_history t JOIN job_applications a ON a.id = t.application_id WHERE a.candidate_user_id = $1`},
	{"ujian", `SELECT a.id, a.status, a.started_at, a.finalized_at, r.score, r.status AS status_nilai
	           FROM exam_attempts a LEFT JOIN exam_results r ON r.attempt_id = a.id WHERE a.candidate_user_id = $1`},
	{"interview", `SELECT i.starts_at, i.ends_at, i.timezone, i.mode, i.status FROM interviews i
	               JOIN job_applications a ON a.id = i.application_id WHERE a.candidate_user_id = $1`},
	{"pemberitahuan", `SELECT subject, body, created_at FROM notifications WHERE user_id = $1`},
	{"talent_pool", `SELECT opted_in, consent_version, source, created_at FROM talent_pool_consents WHERE user_id = $1 ORDER BY id`},
	{"persetujuan", `SELECT purpose, granted, version, source, created_at FROM consent_events WHERE user_id = $1 ORDER BY id`},
	{"permintaan_data", `SELECT kind, channel, status, outcome, response, due_at, closed_at, created_at FROM data_subject_requests WHERE user_id = $1 ORDER BY created_at`},
}

// Export mengumpulkan data kandidat sebagai peta bagian -> daftar baris (JSON).
func Export(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for _, s := range exportSections {
		var b []byte
		if err := pool.QueryRow(ctx, `SELECT coalesce(jsonb_agg(to_jsonb(x)), '[]'::jsonb) FROM (`+s.sql+`) x`, userID).Scan(&b); err != nil {
			return nil, err
		}
		out[s.name] = b
	}
	return out, nil
}
