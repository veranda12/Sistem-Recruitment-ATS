-- Pekerjaan 1-7 (BRD Bab 6): ekspor rekap hasil tes dan metrik psikotes tanpa identitas. Hanya memperluas daftar jenis;
-- baris lama pasti memenuhi CHECK baru.
ALTER TABLE exports DROP CONSTRAINT exports_kind_check;
ALTER TABLE exports ADD CONSTRAINT exports_kind_check CHECK (kind IN ('funnel', 'applications', 'mpp', 'tests', 'psikotes'));
