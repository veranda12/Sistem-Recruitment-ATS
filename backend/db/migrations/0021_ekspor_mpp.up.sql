-- Paket 5 BRD (Bab 6, laporan no. 1): ekspor laporan MPP Fulfillment per PTK lewat mekanisme ekspor yang ada.
-- Memperluas daftar jenis ekspor; baris lama pasti memenuhi CHECK baru. Kompatibel mundur.
ALTER TABLE exports DROP CONSTRAINT exports_kind_check;
ALTER TABLE exports ADD CONSTRAINT exports_kind_check CHECK (kind IN ('funnel', 'applications', 'mpp'));
