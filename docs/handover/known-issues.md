# Known Issues dan Keterbatasan

Daftar jujur hal yang belum dikerjakan, belum diuji, atau dibatasi lingkungan. Status uji aktual: `docs/STATUS.md`.

## Belum diimplementasikan

| Area | Keterangan | Dampak |
|---|---|---|
| Tracing OpenTelemetry | Log JSON + metrik Prometheus ada; tracing belum | Korelasi lintas proses via request ID saja |
| Asynq untuk outbox | Outbox dikonsumsi worker langsung dari PostgreSQL (ADR-0003). Asynq hanya dipakai sebagai sinyal antrean pembacaan CV (ADR-0008), dengan PostgreSQL tetap sumber kebenaran | Latensi dispatch outbox ~1 detik |
| Tanda tangan artefak rilis | Checksum SHA-256 saja | - |
| Login SSO (OIDC/SAML) | Tidak dikerjakan pada putaran ini | Staf masuk dengan email + sandi + MFA |
| Pengiriman WhatsApp sungguhan | Kanal, preferensi kandidat (opt-in), template, dan log siap; pengirim hanya mode `file` (dev). `WHATSAPP_MODE=meta` ditolak konfigurasi | Butuh akun WhatsApp Business API + template yang disetujui Meta |
| Proctoring kamera | Hanya log perilaku (pindah tab, keluar layar penuh, tempel teks, kehilangan fokus) sebagai catatan untuk penguji, bukan bukti kecurangan | - |
| Sebagian endpoint admin di kontrak OpenAPI | Endpoint baru (template pesan, peran kustom, migrasi workflow, papan/kalender, privasi) sudah ada di `contracts/openapi.yaml`; endpoint admin lama (pengguna, penugasan, pengaturan, audit, daftar peran) belum dideskripsikan, meski teruji integrasi + E2E | Klien pihak ketiga perlu membaca handler |
| Workflow khusus untuk track tambahan | Workflow ber-track hanya dibuat seed (tiga track bawaan); belum ada API membuat workflow baru. Track tambahan memakai workflow umum dan tidak dapat diberi syarat wajib workflow khusus | Track tambahan mengikuti alur workflow umum |
| Label track battery untuk track tambahan | `assessment_batteries.track` (modul ujian, Developer 1) tetap CHECK tiga nilai | Battery untuk track tambahan dibuat tanpa label track |
| Retensi otomatis | Tersedia, **mati secara bawaan**; aktifkan setelah keputusan legal (`docs/product/privacy.md`) | - |
| VAPT independen | Belum dilakukan. Paket kesiapan, kriteria masuk/keluar, dan pindai internal pra-VAPT di `vapt-readiness.md` | Tidak ada klaim lulus uji keamanan |
| Kerentanan alat pengembangan (vitest, Playwright, tar lewat Tailwind, typescript-eslint) | Perbaikan hanya di versi major atau mengubah alat bersama; register INT-06 sampai INT-08 di `vapt-readiness.md`. Tidak ikut artefak rilis | Risiko di mesin pengembang/CI, bukan di server produksi |
| Lisensi Redis 8 | Skrip dev Windows memakai Redis 8.10.3 (RSALv2/SSPLv1/AGPLv3). Untuk produksi disarankan Valkey (BSD-3-Clause), kompatibel protokol; belum diuji dengan Valkey | Tinjauan Legal pelanggan (`dependencies.md`) |

## Belum diuji / dibatasi lingkungan

| Hal | Alasan |
|---|---|
| Redis dengan dua instance API (cache publik, limiter global) | Redis tersedia di dev (manual, `redis-start.ps1`) dan diuji dengan antrean CV; skenario dua instance API belum diuji |
| Dua replika API + resume lintas instance | Tidak ada staging; desain stateless, skrip uji tersedia |
| Nginx, systemd, TLS, PITR WAL, restic/MinIO | Tidak ada server Linux; artefak dibangun, konfigurasi belum dijalankan |
| Pemindai malware (ClamAV) di produksi | Di dev Windows: ClamAV 1.5.5 + clamd teruji lewat `CommandScanner` (bersih, terinfeksi via signature lokal, berkas tak terbaca -> tertahan). `main.cvd` belum terunduh karena rate limit CDN (hanya `daily` + `bytecode`); belum diuji di Linux dengan `--fdpass` |
| Zoom 200% dan screen reader nyata | Diuji: keyboard, skip link, label, live region, viewport 390/1440 lewat Playwright; belum diuji dengan NVDA/VoiceOver |
| Uji beban di staging | Uji beban dijalankan di satu laptop (API, DB, generator bersama); lihat `docs/operations/load-test-report.md`. Tidak ada klaim kapasitas produksi |
