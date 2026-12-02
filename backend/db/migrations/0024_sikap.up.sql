-- Pekerjaan 1-3b (BRD 5.2-5.4, UAT-38): Sikap Kerja / SJT. Soal pilihan dengan poin per opsi (Likert atau SJT),
-- dimensi, dan kode pasangan konsistensi di question_versions.config. Hanya memperluas CHECK.
ALTER TABLE question_versions DROP CONSTRAINT question_versions_kind_check;
ALTER TABLE question_versions ADD CONSTRAINT question_versions_kind_check CHECK (kind IN ('single', 'multiple', 'essay', 'kraepelin', 'ketelitian', 'sikap'));
