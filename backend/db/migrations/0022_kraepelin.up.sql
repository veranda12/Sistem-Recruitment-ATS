-- Paket 6 BRD (Bab 5.2, UAT-38/39): psikotes Kraepelin/Pauli digital.
-- Satu soal Kraepelin = konfigurasi (kolom, baris, detik per kolom) di question_versions.config. Deret angka tidak disimpan:
-- dibangkitkan deterministik dari seed attempt, sehingga tiap peserta mendapat deret berbeda dan server dapat menilai ulang.
-- Kompatibel mundur: binary lama tidak membuat soal kraepelin; kolom baru bernilai bawaan untuk baris lama.

-- ADD COLUMN dengan default tidak menulis ulang baris, jadi trigger immutable versi soal tidak terpicu.
ALTER TABLE question_versions ADD COLUMN config jsonb NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE question_versions DROP CONSTRAINT question_versions_kind_check;
ALTER TABLE question_versions ADD CONSTRAINT question_versions_kind_check CHECK (kind IN ('single', 'multiple', 'essay', 'kraepelin'));

-- Hasil Kraepelin berupa metrik untuk ditinjau manusia: tidak ada lulus otomatis (passed NULL) dan rilisnya tidak
-- memindahkan tahap lamaran secara otomatis.
ALTER TABLE exam_results
    ADD COLUMN review_required boolean NOT NULL DEFAULT false,
    ADD COLUMN metrics jsonb;
