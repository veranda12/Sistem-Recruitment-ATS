-- Pekerjaan 1-3c (BRD 5.2, UAT-38): gambar untuk soal bergambar (CFIT/figural). Gambar diunggah examiner ke bank soal,
-- diubah ulang menjadi PNG di server (membuang metadata dan muatan tersembunyi), dan dirujuk dari teks soal/opsi
-- dengan token [gambar:<id>]. Peserta hanya dapat mengambil gambar yang dirujuk butir percobaannya sendiri.
CREATE TABLE exam_images (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid NOT NULL,
    bank_id     uuid NOT NULL,
    file_name   text NOT NULL CHECK (length(file_name) BETWEEN 1 AND 150),
    width       integer NOT NULL CHECK (width BETWEEN 1 AND 2000),
    height      integer NOT NULL CHECK (height BETWEEN 1 AND 2000),
    size_bytes  integer NOT NULL CHECK (size_bytes > 0),
    sha256      bytea NOT NULL CHECK (length(sha256) = 32),
    object_key  text NOT NULL UNIQUE,
    created_by  uuid REFERENCES users(id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (org_id, bank_id) REFERENCES question_banks (org_id, id) ON DELETE RESTRICT
);
CREATE INDEX exam_images_bank_idx ON exam_images (bank_id, created_at DESC);
-- Gambar yang sudah dirujuk soal tidak boleh berubah; tidak ada hapus (soal berversi tetap dapat dibuka ulang).
CREATE TRIGGER exam_images_immutable BEFORE UPDATE OR DELETE ON exam_images
    FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
