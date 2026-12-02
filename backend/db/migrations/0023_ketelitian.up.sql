-- Pekerjaan 1-3a (BRD 5.2, UAT-38): tes Ketelitian & Kecepatan. Peserta membandingkan pasangan teks (sama/beda);
-- pasangan dibangkitkan dari seed attempt seperti Kraepelin, konfigurasi di question_versions.config.
-- Hanya memperluas CHECK; baris lama memenuhi CHECK baru. Jalankan di luar jam ujian (pemeriksaan ulang memindai tabel).
ALTER TABLE question_versions DROP CONSTRAINT question_versions_kind_check;
ALTER TABLE question_versions ADD CONSTRAINT question_versions_kind_check CHECK (kind IN ('single', 'multiple', 'essay', 'kraepelin', 'ketelitian'));
