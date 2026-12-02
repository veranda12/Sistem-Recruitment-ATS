# Pekerjaan 1: jalur Assessment (Developer 1)

Sumber daftar pekerjaan: `docs/PEMBAGIAN-KERJA-1.md`. Log harian: `docs/daily-report-working.md` (Pengerjaan 11 dan 12 untuk 1-1 sampai 1-3). Branch: `feat/1-assessment` (dari `main` `99ba892`), belum di-commit.

## Tujuan dan kriteria selesai
Memenuhi sisa BRD Bab 5 (psikotes) sebagai tambahan di atas protokol ujian yang ada, tiap pekerjaan lulus gerbang (check-all, Playwright penuh, test-upgrade) sebelum lanjut; narasi AI tidak pernah mengubah skor/lulus/tahap.

## Keputusan pemilik
| Kode | Keputusan |
|---|---|
| H1-H4 (Kraepelin) | Timer di perangkat + server menandai pola; hasil metrik tanpa lulus otomatis; paket khusus; dikerjakan sesi ini |
| J1-J4 (1-3) | Ketelitian = pasangan sama/beda dibangkitkan dari seed; CFIT = mesin gambar + soal orisinal; Sikap = skor + dimensi + konsistensi; urutan Ketelitian, Sikap, Gambar |
| 1-4 | Subtes dijadwalkan terpisah lalu digabung; lulus = skor berbobot >= ambang DAN tiap subtes >= cut-off; Kraepelin dinilai kategori oleh HR (Kurang 40, Cukup 60, Baik 80, Baik Sekali 100); generator = sampel acak per peserta dari kelompok soal |
| 1-5 | Wajib LLM lokal Ollama (sudah terpasang, pengaktifan ditunda: bawaan mati); hanya staf berizin; saklar per modul AI dan per track; narasi immutable + catatan peninjau |

## Status (2026-12-02)
- [x] 1-1 uji upgrade 0022, STATUS/handover
- [x] 1-2 angka harga di dokumen proposal (milik pemilik, tidak di-commit)
- [x] 1-3a Ketelitian (0023), 1-3b Sikap/SJT (0024), 1-3c gambar soal (0025): lulus gerbang (check-all 10/10, Playwright 48, upgrade 22 ke 25)
- [ ] 1-4 Battery (0026): kode + unit + integrasi (`TestBatteryEndToEnd`, `TestDrawDiffersBetweenParticipants`) + E2E `battery.spec.ts` lulus; gerbang penuh ulang berjalan (percobaan 1 gagal gofmt dan tipe E2E, sudah diperbaiki)
- [x] 1-5 AI interpretasi (0027): kode selesai dan build/vet/gofmt/sqlc diff bersih; unit `internal/ai` lulus; typecheck, lint, Vitest lulus. `go test ./... -count=1 -p 1` dengan DB `_test` lulus penuh, termasuk `TestAIInterpretation` dan `TestAIUnavailableWithoutServer` (`internal/app/ai_test.go`, Ollama palsu). Dokumen selesai (modules.md, admin-manual.md). E2E `tests/e2e/ai.spec.ts` (Ollama palsu :18090, `AI_OLLAMA_*` di `playwright.config.ts`) lulus. Temuan: cabang topik AI sempat tidak terpasang di `WorkerHandler` (E2E menangkapnya; test integrasi kini memakai `WorkerHandler` asli). Gerbang penuh lulus (2026-12-02): check-all 10/10, Playwright 50 lulus (49 + satu test CV di slice.spec yang tersaring, dijalankan terpisah; cv.spec.ts tidak dijalankan), upgrade skema 22 ke 27 data utuh. Kode: `backend/internal/exam/ai.go`, `internal/ai/{ollama,prompt}.go`, saklar `ai.enabled.psikotes.<TRACK>` di `settings.Specs`, UI `AISection` di `psikotesResult.tsx`.
- [x] 1-6 QR kartu peserta + absensi (0028): kode, test integrasi/unit/Vitest, E2E `attendance.spec.ts`, dokumen selesai; dependency baru `qrcode-generator` (disetujui pemilik). Gerbang penuh lulus (2026-12-02): check-all 10/10, Playwright 51, upgrade 22 ke 28
- [x] 1-7 laporan hasil tes + ekspor Kraepelin (0029): `reporting/tests.go`, bagian "Hasil tes" di `/staf/laporan` (`testsReport.tsx`), ekspor `tests` dan `psikotes`; unit, integrasi `TestTestResultsReport`, E2E `tests-report.spec.ts`, dokumen selesai. Gerbang penuh lulus (2026-12-02): check-all 10/10, Playwright 52, upgrade 22 ke 29

## UAT (2026-12-02)
`docs/handover/uat-assessment.md`: 59 kasus otomatis (36 murni negatif, 16 positif, 7 campuran) di `backend/internal/app/uat_*_test.go` lulus semua, ditambah bukti pendukung dan 10 kasus manual (UAT-M01 sampai M10) yang BELUM dijalankan. Temuan dan observasi untuk keputusan pemilik ada di bagian 6 dokumen itu (terutama scope unit untuk absensi/monitor jadwal).

## Referensi kode 1-4
`backend/internal/exam/battery.go` (`ScoreBattery`, `EvaluateBatteries`, `ReviewScore`), `draw.go` (generator), hook di `staff.go` (`ReleaseSchedule`, `GradeEssay`), event `exam.battery_completed` di `backend/internal/app/worker.go`, UI `frontend/src/features/backoffice/battery.tsx` dan `psikotesResult.tsx`.

## Langkah berikutnya
1. Kerjakan 1-6 (QR kartu peserta + absensi), lalu 1-7 (laporan hasil tes + ekspor Kraepelin); gerbang penuh tiap pekerjaan.
2. Tulis Pengerjaan 13+ di daily report; minta persetujuan pemilik untuk commit/merge (cek ulang nomor migrasi terhadap `main`).
