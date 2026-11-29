-- Syarat pendidikan per lowongan (BRD 3.3, 8.4). Diperiksa aplikasi saat melamar terhadap profil terkini kandidat.
-- min_education: jenjang minimum; SMA_SMK < D3 < S1_D4 < S2 (D4 setara S1). NULL = tanpa syarat (perilaku lama).
-- min_gpa: IPK minimum pada riwayat pendidikan yang memenuhi jenjang minimum; NULL = tanpa syarat IPK.
-- Lowongan track MT_S1_D4 wajib min_education S1_D4 atau lebih tinggi (diperiksa aplikasi saat lowongan dibuat).
ALTER TABLE job_openings
    ADD COLUMN min_education text CHECK (min_education IS NULL OR min_education IN ('SMA_SMK', 'D3', 'S1_D4', 'S2')),
    ADD COLUMN min_gpa numeric(3,2) CHECK (min_gpa IS NULL OR min_gpa BETWEEN 0 AND 4),
    ADD CONSTRAINT job_openings_min_gpa_needs_level CHECK (min_gpa IS NULL OR min_education IS NOT NULL);
