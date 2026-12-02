-- name: InsertExamImage :one
INSERT INTO exam_images (org_id, bank_id, file_name, width, height, size_bytes, sha256, object_key, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetExamImage :one
SELECT * FROM exam_images WHERE id = $1;

-- name: ListBankImages :many
SELECT * FROM exam_images WHERE bank_id = $1 ORDER BY created_at DESC LIMIT 200;

-- name: CountImagesInBank :one
-- Rujukan gambar di soal wajib menunjuk gambar di bank yang sama.
SELECT count(*)::int FROM exam_images WHERE bank_id = @bank_id AND id = ANY(@ids::uuid[]);
