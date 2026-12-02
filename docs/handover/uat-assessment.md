# UAT jalur Assessment (pekerjaan 1-1 sampai 1-7)

Dokumen ini memuat kasus uji penerimaan untuk pekerjaan jalur Assessment: psikotes Kraepelin, Ketelitian, Sikap/SJT, gambar soal, Assessment Battery, interpretasi AI, kartu peserta dengan absensi, dan laporan hasil tes. Format kasus mengikuti `uat-template.md`. Data fiktif (PT Arunika Daya Persada).

## 1. Cara kerja dan batasan

- **Kasus otomatis (A):** dijalankan lewat API sungguhan dengan PostgreSQL riil (`backend/internal/app/uat_*_test.go`). Nomor kasus ada di nama subtes, misalnya `UAT-K01`. Satu kasus dapat berisi beberapa pemeriksaan.
- **Bukti pendukung (E):** test integrasi dan E2E yang sudah ada dan menutup alur panjang (battery, workflow, antarmuka peramban).
- **Kasus manual (M):** perlu manusia, perangkat nyata, atau layanan yang belum diaktifkan. **Belum dijalankan oleh pengembang**; tabel 5 memuat langkahnya untuk dijalankan tim UAT.
- Jenis: **P** = positif (alur benar harus berhasil), **N** = negatif (masukan atau pelaku salah harus ditolak dengan aman).
- Pelaku seed: HR Admin Operasional `hr.ops`, HR Admin TI `hr.ti`, Recruiter `rekruter.ops`, Examiner `penguji`, Super Admin `admin`, kandidat `sari.kandidat`. Sandi dari seed (`SEED_PASSWORD`), tidak ditulis di sini.

## 2. Menjalankan ulang

```powershell
cd backend
$env:DATABASE_URL_TEST = '<dsn database berakhiran _test>'   # isi database dihapus saat test
go test ./internal/app -run 'TestUAT' -count=1 -p 1 -v
```

Bukti pendukung: tambahkan `-run 'TestUAT|TestBatteryEndToEnd|TestDrawDiffersBetweenParticipants|TestKetelitianAttemptScoringAndWorkflow|TestKraepelinReleaseDoesNotMoveApplication|TestAIInterpretation|TestAttendanceCardAndCheckIn|TestTestResultsReport'`. E2E peramban: `npx playwright test` dari `frontend/` (lihat `CLAUDE.md`).

## 3. Hasil eksekusi (2026-12-02)

| Kelompok | Kasus | P | N | P/N (campuran) | Hasil |
|---|---|---|---|---|---|
| Ketelitian (K) | 10 | 2 | 7 | 1 | Lulus |
| Kraepelin dan nilai tinjauan (R) | 7 | 2 | 4 | 1 | Lulus |
| Sikap/SJT (S) | 5 | 1 | 4 | 0 | Lulus |
| Gambar soal (G) | 7 | 2 | 4 | 1 | Lulus |
| Battery (B) | 5 | 1 | 4 | 0 | Lulus |
| Interpretasi AI (A) | 7 | 2 | 4 | 1 | Lulus |
| Kartu dan absensi (H) | 9 | 2 | 5 | 2 | Lulus |
| Laporan hasil tes (L) | 9 | 4 | 4 | 1 | Lulus |
| **Total otomatis** | **59** | **16** | **36** | **7** | **59 lulus, 0 gagal** |

Kasus campuran memuat skenario positif dan negatif sekaligus (mis. nilai valid diterima, nilai salah ditolak). Kasus murni negatif (masukan atau pelaku salah ditolak) ada 36 dari 59 (61 persen).

Dijalankan: `go test ./internal/app -run 'TestUAT|<bukti pendukung>' -count=1 -p 1 -v`: 57 subtes UAT (beberapa subtes memuat lebih dari satu nomor kasus, mis. K04 memuat K05 dan K06) dan 9 test bukti pendukung lulus. Suite penuh (`check-all.ps1`), Playwright penuh, dan uji upgrade dijalankan terpisah pada gerbang tiap pekerjaan (terakhir gerbang 1-7: check-all 10/10, Playwright 52 lulus, upgrade skema 22 ke 29 data utuh).

## 4. Kasus otomatis

### K. Tes Ketelitian dan Kecepatan

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-K01 | P | Peserta menjawab semua pasangan dengan benar lalu kirim | Skor 100, lulus, tanpa wajib tinjauan; hasil staf tanpa nama/email/NIK | `TestUATKetelitian` |
| UAT-K02 | N | Semua jawaban dibalik | Skor 0, tidak lulus | idem |
| UAT-K03 | P | Hanya satu halaman dijawab | Soal kosong tidak dihitung salah: skor 40, dijawab 10, salah 0 | idem |
| UAT-K04 | N | Tanda `X`, tanda lebih banyak dari pasangan, atau bentuk jawaban digit | 422 untuk ketiganya | idem |
| UAT-K05 | N | Kandidat lain membaca, menyimpan, atau mengirim ke percobaan orang | 404 | idem |
| UAT-K06 | N | Tanpa login membuka percobaan atau memulai ujian | 401 | idem |
| UAT-K07 | N | Kirim dua kali: kunci sama, kunci berbeda; simpan setelah selesai | Kunci sama 200 (bukti sama); kunci berbeda 409 `attempt_finalized`; simpan 409; satu hasil per percobaan | idem |
| UAT-K08 | N | Kirim dengan revisi usang | 409 `stale_revision` | idem |
| UAT-K09 | N | Kandidat, recruiter, tanpa login membuka hasil psikotes; id tidak ada; id bukan UUID | 403, 403, 401, 404, 404 | idem |
| UAT-K10 | P/N | Undang ulang peserta yang sama; kandidat membuat jadwal; jadwal tutup sebelum buka; paket tidak ada | `already_invited`; 403; 422; 422 | idem |

### R. Kraepelin/Pauli dan nilai tinjauan

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-R01 | P | Semua kolom dijawab benar | Akurasi 100, tanpa lulus otomatis (`passed` kosong), wajib ditinjau | `TestUATKraepelin` |
| UAT-R02 | N | Semua jawaban salah | Akurasi 0 dan tetap tanpa vonis otomatis | idem |
| UAT-R03 | N | Tidak mengerjakan apa pun lalu kirim | Kecepatan 0, dijawab 0, tetap dapat dikirim | idem |
| UAT-R04 | N | Jawaban berhuruf, terlalu panjang, atau berspasi | 422 | idem |
| UAT-R05 | P | Dua peserta pada jadwal sama | Deret angka berbeda, urutan kolom tetap, tidak ada `seed` atau kunci jawaban di respons | idem |
| UAT-R06 | N | Soal dengan kolom/baris/detik di luar batas; recruiter membuat soal; paket campuran; durasi paket terlalu pendek | 422, 422, 422, 403, 422, 422 | idem |
| UAT-R07 | P/N | Nilai tinjauan: empat kategori; kategori tidak dikenal/kosong; recruiter; kandidat; hasil yang tidak wajib ditinjau | 40/60/80/100 tersimpan dan tiap perubahan diaudit; 422, 422, 403, 403; 409 `not_review_required` | idem |

### S. Sikap Kerja/SJT

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-S01 | N | Impor CSV tanpa dimensi dan dengan poin tidak sebanyak opsi | Pratinjau `valid=false`; impor 409; tidak ada soal tersimpan | `TestUATSikap` |
| UAT-S02 | N | Impor dengan digest dari isi CSV yang berbeda; recruiter mengimpor | Ditolak (bukan 201); 403 | idem |
| UAT-S03 | P | Jawaban terbaik pada semua pernyataan | Jenis `sikap`, konsistensi terisi, lulus | idem |
| UAT-S04 | N | Dua pernyataan semakna dijawab bertolak belakang | Konsistensi di bawah 100 | idem |
| UAT-S05 | N | Opsi atau butir yang tidak ada | 422 | idem |

### G. Gambar soal

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-G01 | P | Unggah PNG valid | 201, token `[gambar:<id>]`, tanpa kunci objek atau hash di respons | `TestUATGambar` |
| UAT-G02 | N | SVG, teks berekstensi png, berkas kosong | 422, 422, 4xx | idem |
| UAT-G03 | N | Berkas lebih dari 2 MB | 413 | idem |
| UAT-G04 | N | Kandidat, recruiter, tanpa login mengunggah; bank tidak ada | 403, 403, 401, 404 | idem |
| UAT-G05 | P | PNG berisi muatan `<script>` tambahan | Diencode ulang: muatan hilang, `image/png`, `nosniff` | idem |
| UAT-G06 | N | Recruiter, kandidat di luar percobaan, tanpa login, id bukan UUID melihat gambar | 403, 403/404, 401, 404 | idem |
| UAT-G07 | P/N | Impor soal dengan token gambar bank lain, token tidak ada, dan token bank sendiri | Dua pertama ditolak (pratinjau invalid, impor 409); token bank sendiri diterima | idem |

### B. Assessment Battery

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-B01 | P | Terbitkan battery lalu versi kedua | 201 dan 201, nomor versi 2, satu battery di daftar | `TestUATBattery` |
| UAT-B02 | N | Komponen kosong, paket tidak ada, bobot 0 atau negatif, cut-off negatif atau di atas 100, paket ganda, 11 subtes | 422 untuk semuanya | idem |
| UAT-B03 | N | Ambang 101 atau negatif, track salah, kunci sama dengan paket, kunci tidak valid | 422; tidak ada battery tersimpan dari percobaan gagal | idem |
| UAT-B04 | N | Recruiter, kandidat, tanpa login menerbitkan; recruiter melihat hasil; battery tidak ada | 403, 403, 401, 403, 404; hasil kosong 200 untuk HR | idem |
| UAT-B05 | N | Mengubah atau menghapus versi battery lewat basis data | Ditolak (immutable) | idem |

### A. Interpretasi AI (Ollama palsu)

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-A01 | N | Fitur dalam keadaan bawaan | `configured=true`, `enabled=false`; permintaan 409 `ai_disabled`; model tidak dipanggil | `TestUATAI` |
| UAT-A02 | N | Saklar track STAFF dinyalakan; nilai `"ya"` atau angka; HR (bukan admin) mengubah saklar | Track OPERATOR tetap mati; 422, 422; 403 | idem |
| UAT-A03 | N | Kandidat, recruiter, tanpa login, HR unit lain, id tidak ada, id bukan UUID | 403, 403, 401, 404 (di luar scope), 404, 404 | idem |
| UAT-A04 | P | Saklar dinyalakan lalu minta interpretasi | 202; narasi `done` dengan bagian "Panduan probing wawancara"; input ke model tanpa email/NIK | idem |
| UAT-A05 | P/N | Catatan peninjau: valid, verdict kosong, catatan 2001 karakter, id tidak ada, HR unit lain | 204; 422; 422; 404; 404; hanya satu catatan tersimpan | idem |
| UAT-A06 | N | Model gagal lalu diminta ulang | Baris `failed` berisi galat; permintaan ulang berhasil; dua narasi `done` tetap utuh | idem |
| UAT-A07 | P | Saklar dimatikan kembali | Permintaan baru 409; riwayat tetap terbaca | idem |

### H. Kartu peserta dan absensi sesi

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-H01 | P | Kandidat membuka kartu | Kode `XXXX-XXXX-XXXX`, stabil antarpermintaan, unik per peserta | `TestUATAbsensi` |
| UAT-H02 | N | Kartu orang lain, tanpa login, undangan tidak ada, id bukan UUID, staf | 404, 401, 404, 404, 403 | idem |
| UAT-H03 | N/P | Mulai ujian di jadwal wajib hadir sebelum dicatat; jadwal tanpa kewajiban | 409 `attendance_required`; jadwal tanpa kewajiban 201 | idem |
| UAT-H04 | N | Recruiter, kandidat, tanpa login melakukan check-in | 403, 403, 401; tidak ada baris absensi | idem |
| UAT-H05 | N | Kode acak, kode jadwal lain, kode spasi, tanpa kode, kode terpotong | 404, 404, 422, 422, 404; tidak ada baris absensi | idem |
| UAT-H06 | P | Check-in dengan huruf kecil tanpa tanda hubung, lalu ulang | 200; ulang `alreadyCheckedIn` dengan waktu sama; satu baris; peserta dapat mulai | idem |
| UAT-H07 | P/N | Check-in manual: tanpa alasan, alasan 3 dan 501 karakter, peserta jadwal lain, peserta tidak ada, lalu valid | 422, 422, 422, 404, 404; valid 200 dan peserta dapat mulai | idem |
| UAT-H08 | N | Mengubah atau menghapus absensi; audit; monitor | Ditolak; audit `exam.attendance` dua baris (alasan manual tercatat); monitor memuat waktu hadir | idem |
| UAT-H09 | N | 130 tebakan kode beruntun oleh satu pengawas | Dibatasi 429 | idem |

### L. Laporan hasil tes

| ID | J | Skenario | Hasil diharapkan | Bukti |
|---|---|---|---|---|
| UAT-L01 | P | Dua hasil Ketelitian (satu lulus, satu tidak) | Peserta 2, lulus 1, tidak lulus 1, 50 persen, rata-rata skor 50; total tiga peserta bersama Kraepelin | `TestUATLaporanHasilTes` |
| UAT-L02 | P | Hasil Kraepelin dilaporkan lalu diberi nilai tinjauan | Tanpa keputusan 1, wajib ditinjau 1, belum ditinjau 1, persen lulus kosong; setelah tinjauan belum ditinjau 0 dan distribusi "baik" 1 | idem |
| UAT-L03 | P | Pareto paket tidak lulus | Satu entri paket dengan jumlah 1 | idem |
| UAT-L04 | P/N | Filter track dan rentang | Track STAFF kosong, OPERATOR dua baris; rentang 2020 kosong; rentang hari ini inklusif | idem |
| UAT-L05 | N | Track salah, from lebih besar dari to, format tanggal salah, lebih dari 2 tahun, tanggal ngawur | 422 untuk semuanya | idem |
| UAT-L06 | N | Recruiter, kandidat, tanpa login, HR unit lain, Super Admin | 403, 403, 401; HR unit TI tidak melihat hasil unit Operasional (0 baris); Super Admin melihat semua | idem |
| UAT-L07 | N | Ekspor oleh recruiter dan tanpa login; jenis tidak dikenal; track salah; rentang terbalik | 403, 401, 422, 422, 422 | idem |
| UAT-L08 | N | Jadwal bernama `=SUM(1+1)` diekspor | Sel dinetralkan jadi `'=SUM(1+1)`; total peserta CSV sama dengan layar | idem |
| UAT-L09 | P | Ekspor metrik psikotes | Kraepelin memuat deret jawaban per kolom; tidak ada nama, email, NIK; filter track STAFF hanya berisi header | idem |

### E. Bukti pendukung (alur panjang dan antarmuka)

| ID | Cakupan | Bukti | Hasil |
|---|---|---|---|
| UAT-E01 | Battery penuh: tiga subtes, generator soal, cut-off, lulus/tidak lulus, event workflow | `TestBatteryEndToEnd`, `TestDrawDiffersBetweenParticipants` | Lulus |
| UAT-E02 | Rilis hasil Ketelitian menggerakkan workflow; hasil bertanda tidak memindahkan tahap | `TestKetelitianAttemptScoringAndWorkflow`, `TestKraepelinReleaseDoesNotMoveApplication` | Lulus |
| UAT-E03 | PIN sesi bersama kewajiban hadir | `TestExamSessionPIN`, `TestAttendanceCardAndCheckIn` | Lulus |
| UAT-E04 | Antarmuka peramban, ponsel 390 px: Ketelitian, Sikap, gambar, battery, interpretasi AI, kartu QR dan absensi, laporan hasil tes | `ketelitian`, `sikap`, `gambar`, `battery`, `ai`, `attendance`, `tests-report` di `tests/e2e` | Lulus (Playwright 52) |
| UAT-E05 | Upgrade skema dari rilis `main` (22 ke 29), data lama utuh | `ops\windows\test-upgrade.ps1 -FromRef main` | Lulus |

## 5. Kasus manual (belum dijalankan)

| ID | Skenario | Langkah singkat | Hasil diharapkan |
|---|---|---|---|
| UAT-M01 | Pindai QR kartu dengan pemindai nyata | Buka kartu di ponsel kandidat; pengawas memindai dengan pemindai USB atau aplikasi pemindai yang mengetik kode ke kolom Kode kartu | Kode terbaca utuh dan check-in tercatat |
| UAT-M02 | Kartu terbaca di ponsel nyata | Buka kartu di ponsel kecil dan layar redup; kecerahan sedang | QR tidak terpotong dan terpindai dari jarak wajar |
| UAT-M03 | Interpretasi AI dengan Ollama asli | Isi `AI_OLLAMA_URL` dan `AI_OLLAMA_MODEL`, nyalakan saklar track, minta interpretasi | Narasi berisi empat bagian, tanpa memutuskan lulus/tidak; psikolog menilai kualitas (waktu tunggu dicatat) |
| UAT-M04 | Kraepelin di ponsel dan PC nyata | Kerjakan tes penuh dengan jari (papan angka) dan papan ketik | Waktu per kolom akurat, tidak ada jawaban hilang, kurva kerja wajar |
| UAT-M05 | Ketelitian di ponsel nyata | Kerjakan 2 halaman dengan jari | Tombol SAMA/BEDA mudah ditekan, tidak ada geser horizontal |
| UAT-M06 | Soal bergambar (CFIT) di layar kecil | Kerjakan soal berisi gambar contoh dari `docs/contoh-soal-gambar` | Gambar jelas dan opsi gambar dapat dipilih |
| UAT-M07 | Ekspor CSV di Excel | Unduh rekap dan metrik, buka di Excel Indonesia | Pemisah titik koma terbaca, desimal koma, huruf Indonesia benar |
| UAT-M08 | Beban sesi | Mulai dan simpan jawaban oleh banyak peserta serentak (mis. 100) | Tanpa galat 5xx; kuota pembatas tidak menolak peserta sah |
| UAT-M09 | Pembaca layar dan papan ketik | Telusuri layar kartu, absensi, hasil tes, dan laporan dengan papan ketik saja | Label, fokus, dan urutan baca wajar |
| UAT-M10 | Upgrade pada salinan data produksi | Jalankan migrasi 0023 sampai 0029 pada salinan DB nyata di luar jam ujian | Selesai tanpa kehilangan data; waktu migrasi dicatat |

## 6. Temuan dan observasi

Temuan yang ditemukan selama pengembangan dan UAT, dan statusnya:

| No | Temuan | Status |
|---|---|---|
| 1 | Cabang topik `exam.ai_requested` tidak terpasang di `WorkerHandler`; interpretasi tetap `pending`. Test integrasi saat itu lolos karena test membungkus handlernya sendiri; E2E yang menangkapnya | Diperbaiki; test kini memakai `WorkerHandler` asli |
| 2 | Konsistensi Sikap bernilai `null` terekspor sebagai `0,00` di CSV metrik | Diperbaiki (sel kosong); dijaga `TestPsikotesMetrics` |
| 3 | Filter `cv` pada gerbang membuang satu test CV di `slice.spec.ts` | Diperbaiki pada gerbang berikutnya (filter lebih sempit) |
| 4 | Helper test ekspor memilih ekspor lama bertipe sama sehingga filter track tampak tidak bekerja | Salah di helper, bukan produk; diperbaiki dengan memakai id dari respons permintaan |

Observasi yang membutuhkan keputusan pemilik (tidak diuji sebagai cacat; berdasarkan pembacaan kode):

1. **Absensi, PIN, dan monitor jadwal tidak dibatasi scope unit.** Izin `exams.proctor` dan `exams.manage` berlaku tingkat organisasi (sama dengan penerbitan PIN yang sudah ada), sehingga HR Admin unit lain secara teknis dapat mencatat hadir pada jadwal unit Operasional. Laporan hasil tes dan interpretasi AI sudah dibatasi scope (UAT-L06, UAT-A03). Pilihan: pertahankan (jadwal ujian milik organisasi) atau batasi menurut unit lowongan peserta.
2. **Pareto battery tidak diuji end-to-end lewat antarmuka.** Logika dicakup test unit `TestBatteryReasons`, sedangkan UAT-E01 menutup alur battery penuh tanpa memeriksa pareto.
3. **Pindai lewat kamera peramban belum ada** (kartu bekerja dengan pemindai yang mengetik kode atau ketikan manual). Bila pengawas hanya memiliki ponsel, perlu pekerjaan tambahan.
4. **Interpretasi AI belum diuji dengan model asli** (UAT-M03).
