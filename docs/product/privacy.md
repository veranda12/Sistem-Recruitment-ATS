# Privasi dan Pemrosesan Data Pribadi

Dokumen kerja teknis untuk pemilik kebijakan pelanggan. **Bukan nasihat hukum dan bukan klaim kepatuhan UU No. 27 Tahun 2022 (UU PDP).** Butir bertanda *keputusan* wajib ditetapkan pelanggan (Legal/HR/DPO) sebelum go-live.

## Tujuan pemrosesan dan aliran data

| Tujuan | Data | Sumber -> tujuan | Dasar pemrosesan (*keputusan*) |
|---|---|---|---|
| Akun dan komunikasi | Email, nama, sandi (hash) | Kandidat -> DB -> email | Usulan: persetujuan saat mendaftar / langkah pra-kontrak |
| Verifikasi identitas internal | NIK (terenkripsi), nama | Kandidat -> DB (AES-GCM) | *keputusan* |
| Seleksi | Profil, pendidikan, pengalaman, dokumen, jawaban ujian, nilai, interview, scorecard | Kandidat/staf -> DB, object storage | *keputusan* |
| Bukti transisi workflow | `transition_history.input_summary` (tabel bukti, tidak dapat dianonimkan) hanya menyimpan nilai fakta nonpribadi (nilai ujian, hasil persetujuan, track lowongan). Fakta data pribadi (usia, domisili, pendidikan, histori, hasil MCU) dicatat nama field-nya saja; galat `guard_failed` tidak memuat nilai kandidat | Engine workflow -> DB (bukti) | Akuntabilitas keputusan seleksi (*keputusan*) |
| Migrasi HRIS | Batch (nomor, pembuat, penyetuju, catatan), item (status, employee ID dari HRIS, pesan galat, alasan batal), salinan mapping kolom. Berkas CSV/API memuat NIK, data offer, rekening/BPJS/NPWP lengkap, tetapi **tidak disimpan** di server | HR -> DB; HRIS melaporkan hasil | Pelaksanaan perjanjian kerja (pendaftaran karyawan di HRIS/payroll); pengunduhan/tarikan diaudit dan dibatasi laju, token integrasi hanya hash; anonimisasi membatalkan item antre dan menghapus pesan galat, employee ID dipertahankan sebagai tautan; masuk ekspor data subjek |
| Offer/kontrak | Nomor offer, jenis kontrak, tanggal, ketentuan (gaji/grade), dokumen Offering Letter + PKWT/PKWTT yang dibekukan (tanpa NIK; NIK diisi saat dibuka), jawaban kandidat, tanggal + nomor arsip tanda tangan | HR -> DB; kandidat menjawab | Pelaksanaan perjanjian kerja (*kontrak*); ketentuan hanya `offers.manage`/`offers.approve`, dikosongkan saat anonimisasi, offer yang pernah terbit masuk ekspor data subjek |
| Data karyawan (onboarding) | Bank, pemilik rekening, nomor rekening, BPJS TK/Kesehatan, NPWP (terenkripsi, tampil 4 digit), ukuran seragam/sepatu, kontak darurat (data pihak ketiga, seperlunya) | Kandidat -> DB setelah menerima offer | Pelaksanaan perjanjian kerja + kewajiban hukum (BPJS, pajak); nomor lengkap hanya `onboarding.reveal` beralasan dan diaudit, dihapus saat anonimisasi, tersamar di ekspor data subjek |
| MCU (data kesehatan, klasifikasi khusus) | Klinik dan jadwal rujukan, status kelayakan kerja, ringkasan pembatasan (tanpa diagnosis), tanggal dan masa berlaku, nomor surat klinik | HR -> DB (dari surat hasil klinik) | Kepentingan sah penilaian kelayakan kerja jabatan (*keputusan*); akses hanya `mcu.read`/`mcu.manage`, setiap pembacaan diaudit, dikosongkan saat anonimisasi, masuk ekspor data subjek |
| Data eks-karyawan (histori) | Nama, NIK sebagai blind index HMAC + 4 digit terakhir (tanpa NIK utuh), jabatan/unit terakhir, alasan berakhir, status rehire, catatan disiplin dan rujukan bukti | HR -> DB | Kepentingan sah penilaian kelayakan rehire (*keputusan*); catatan disiplin hanya terlihat pemutus Merah |
| Keberatan kandidat | Uraian keberatan, lampiran dari dokumen kandidat, tanggapan petugas | Kandidat -> DB | Hak keberatan atas keputusan otomatis (BRD 7.5) |
| Keamanan dan audit | IP, user agent (sesi), log audit. Halaman Audit menampilkan rincian hanya untuk aksi persetujuan (ID, jumlah, waktu, nama staf), tanpa data kandidat | Sistem -> DB | Kepentingan sah keamanan (*keputusan*) |
| Pelaporan agregat | Hitungan per tahap | DB -> laporan | Data agregat, tanpa identitas pada funnel |
| Ekspor data pelamar | Nama, email, tahap | DB -> CSV (24 jam) | Izin khusus `pii.export`, teraudit |
| Talent pool | Profil dan riwayat lamaran yang sudah ada (tanpa data baru) | Kandidat -> `talent_pool_consents` | Persetujuan terpisah (BRD 7.5), bawaan tidak setuju, dapat dicabut kapan saja |

Tidak ada pengiriman data ke pihak ketiga oleh aplikasi selain relay SMTP dan pemindai malware milik pelanggan. Tidak ada analitik pihak ketiga, CDN, atau font eksternal.

## Pemberitahuan privasi

Versi yang disetujui kandidat dicatat per pendaftaran (`audit_logs.detail.privacy_notice_version`) dan dalam snapshot lamaran. Nilai saat ini `2026-11-draft`; **teks pemberitahuan final adalah *keputusan* pelanggan** dan versinya diganti di `PrivacyNoticeVersion`.

## Persetujuan talent pool

Terpisah dari registrasi, pemberitahuan privasi, dan lamaran; bawaan tidak setuju. Setiap perubahan menambah satu baris riwayat append-only (waktu, nilai, versi teks, sumber). Teks persetujuan dan versinya didefinisikan di `recruitment.TalentPoolConsentText` dan `TalentPoolConsentVersion` (saat ini `2026-11-v1`); **teks final adalah *keputusan* pelanggan**, dan setiap perubahan teks wajib menaikkan versinya. Ekspor data memuat seluruh riwayat; anonimisasi mencabut persetujuan otomatis (`source = 'erasure'`) tanpa menghapus riwayat, karena riwayat itu tidak memuat data pribadi selain ID akun.

Pemakaian oleh staf (2-10d): pemegang `talentpool.use` hanya melihat nama, kota, jenjang tertinggi, dan ringkasan lamaran anggota pool, lalu mengundang lewat sistem (email ke alamat akun; staf tidak melihat email/telepon). Setiap pencarian dan undangan diaudit. Pencabutan persetujuan langsung mengeluarkan kandidat dari daftar dan membatalkan undangan yang belum terkirim; undangan yang sudah tercatat (`talent_pool_invitations`) tetap sebagai bukti kontak tanpa data pribadi selain ID.

## Retensi (usulan, *keputusan*)

| Kategori | Usulan | Pengaturan |
|---|---|---|
| Akun kandidat tanpa lamaran aktif | 24 bulan sejak aktivitas terakhir | `retention.candidate_months` + `retention.auto_enabled` (bawaan: tidak) |
| Lamaran, snapshot, histori, nilai | 24 bulan setelah keputusan akhir | sama |
| Dokumen kandidat | Sama dengan lamaran; dihapus lunak segera atas permintaan | `documents.deleted_at` |
| Ekspor | 24 jam | otomatis (worker) |
| Log audit | 5 tahun (usulan) | *keputusan* |
| Sesi | Idle 30 menit staf / 2 jam kandidat, absolut 12 jam | env |

Retensi otomatis **tersedia tetapi mati secara bawaan** dan menunggu keputusan nilai.

- **Syarat kandidat:** belum dianonimkan, tidak dalam legal hold, tanpa lamaran aktif, dan aktivitas terakhirnya (akun, profil, sesi, lamaran) lebih lama dari `retention.candidate_months`.
- **Pratinjau (dry-run):** halaman **Privasi data** menampilkan jumlah dan contoh kandidat yang akan dianonimkan.
- **Job worker:** berjalan tiap 6 jam dan tidak melakukan apa pun sampai `retention.auto_enabled` diubah menjadi Ya di **Pengaturan** (perubahan ini berversi dan beralasan).
- **Eksekusi:** setiap anonimisasi berjalan dalam satu transaksi per kandidat, dengan audit `privacy.retention_anonymize` (pelaku `system`).
- **Kategori lain:** lamaran yang sudah diputuskan tetap disimpan tanpa identitas setelah kandidatnya dianonimkan. Penghapusan baris lamaran itu sendiri tidak dilakukan.

## Consent log

Satu tampilan riwayat persetujuan per kandidat (BRD 7.5), di portal kandidat (**Privasi dan data saya**) dan di back office (**Privasi data** -> kandidat -> **Permintaan dan persetujuan**). Sumbernya dua tabel append-only (trigger `forbid_mutation`):

| Tujuan | Tabel | Kapan baris ditambah | Versi teks |
|---|---|---|---|
| Pemberitahuan privasi | `consent_events` (`privacy_notice`) | Saat registrasi | `PrivacyNoticeVersion` |
| Pemberitahuan WhatsApp | `consent_events` (`whatsapp`) | Saat kandidat mengubah pilihan (nilai sama tidak menambah baris); dicabut otomatis saat anonimisasi (`source = 'erasure'`) | `notify.WhatsAppConsentVersion` (`2026-11-v1`) |
| Talent pool | `talent_pool_consents` | Lihat bagian di atas | `TalentPoolConsentVersion` |

Migrasi `0036` mengisi riwayat lama dari audit registrasi dan `candidate_profiles.whatsapp_opt_in_at` (`source = 'backfill'`). Status terkini = baris terbaru per tujuan.

## Permintaan hak subjek data (akses, koreksi, penghapusan, pembatasan)

Setiap permintaan adalah satu baris `data_subject_requests` yang mencatat permintaan, verifikasi, respons, dan hasil (BRD 7.5, UAT-21). Satu permintaan terbuka per jenis per kandidat (indeks unik parsial).

| Langkah | Pelaku | Catatan |
|---|---|---|
| Ajukan dari portal | Kandidat (**Privasi dan data saya**) | Email akun wajib terverifikasi (409 `email_unverified`); verifikasi = sesi akun berverifikasi email (`account_session`). Batas 10 per menit per akun |
| Catat dari kanal lain (surat, email resmi, datang langsung) | Pemegang `privacy.manage` | Catatan verifikasi pemohon wajib (min 10 karakter), metode `manual_document` |
| Batalkan | Kandidat | Hanya selama status `submitted` |
| Mulai proses | Petugas | `expectedVersion`; petugas tercatat sebagai penangan |
| Penuhi / tolak | Petugas | Tanggapan untuk kandidat wajib (10..4000 karakter); kandidat menerima email `data_request_closed` berisi tautan ke halaman privasi (isi tanggapan hanya di portal) |

Tenggat = waktu pengajuan + `privacy.dsar_due_hours` (bawaan 72 jam, rentang 24..720, *keputusan* Legal). Antrean back office mengurutkan permintaan terbuka menurut tenggat dan menandai yang terlambat. Audit: `privacy.request_submitted|recorded|cancelled|started|completed|rejected`.

1. Kandidat mengajukan dari portal, atau petugas mencatat permintaan dari kanal resmi pelanggan sesudah memverifikasi pemohon dengan dokumen. Koreksi NIK selalu lewat petugas (alur empat mata di butir 3).
2. **Akses**: profil, lamaran, timeline, notifikasi tersedia di akun. Permintaan akses yang dipenuhi membuka tombol **Unduh salinan data** di portal kandidat selama 7 hari (`export_until`, audit `privacy.export` dengan `self: true`); kandidat lain mendapat 404. Petugas tetap dapat mengunduh: **Privasi data** -> cari email persis -> **Unduh data (JSON)**. Isinya akun, profil, riwayat, dokumen (metadata), lamaran, riwayat tahap, ujian dan nilai, interview, pemberitahuan, riwayat persetujuan talent pool, consent log (`persetujuan`), dan permintaan hak subjek data (`permintaan_data`). Ekspor tidak memuat rahasia (hash sandi, token, NIK terenkripsi); NIK hanya 4 digit terakhir. Setiap ekspor diaudit (`privacy.export`).
3. **Koreksi**: profil dapat diubah kandidat (snapshot lamaran lama tidak berubah, sebagai bukti proses). **Koreksi NIK** (2-10 bagian b, UAT-16) berapproval empat mata:
   - Diajukan pemegang `identity.correct` (bawaan HR Admin per unit) dari **detail lamaran** sesudah memeriksa KTP/KK asli: NIK baru, alasan (10..1000 karakter), dokumen yang diperiksa (10..500). Akun tanpa lamaran (NIK bentrok saat daftar sehingga identitas tertahan sebagai klaim) dikoreksi dari **Privasi data** -> kandidat, hanya oleh pemegang scope seluruh organisasi.
   - Diputus pemegang `identity.correct_approve` yang **bukan pengaju** (CHECK DB `decided_by <> requested_by`) di antrean **Persetujuan**. Bawaan hanya Super Admin; pelanggan dapat membuat peran kustom (mis. HR Manager).
   - Selama menunggu, NIK baru disimpan terenkripsi di `nik_corrections`; setelah diputus atau dibatalkan, ciphertext dan blind index dihapus dari baris itu dan hanya 4 digit terakhir lama/baru yang tersisa. NIK yang sudah dipakai akun lain ditolak (`nik_in_use`) dan diselesaikan lewat verifikasi identitas manual (`identity_claims`), tanpa merge otomatis.
   - Saat disetujui: NIK akun diganti (status `verified`), **snapshot lamaran tidak diubah** (histori tetap NIK lama), klaim identitas terbuka diselesaikan, dan bila NIK baru cocok data eks-karyawan, lamaran aktif yang belum punya kasus dievaluasi ulang (Need Review). Kandidat menerima email `nik_corrected` tanpa nilai NIK. Audit `identity.correction_requested|approved|rejected|cancelled` tanpa nilai NIK.
4. **Penghapusan**: permintaan penghapusan hanya bisa **dipenuhi seluruhnya** (bukan sebagian); **Penuhi dan anonimkan** menjalankan anonimisasi di transaksi yang sama dengan penutupan permintaan, wajib mengetik ulang email kandidat, dan tidak mengirim email (alamatnya sudah dihapus). Bila ditolak (lamaran aktif, legal hold), petugas menolak permintaan dengan alasan. Jalur langsung **Privasi data** -> **Anonimkan data** tetap ada untuk penghapusan atas dasar lain (wajib dasar penghapusan + ketik ulang email). Anonimisasi menutup permintaan terbuka lain milik kandidat (penghapusan = dipenuhi, lainnya = ditolak), mengganti uraiannya dengan `[dihapus]`, dan mencabut persetujuan WhatsApp.

   **Ditolak bila:**
   - kandidat masih punya lamaran aktif (tolak atau tarik dulu);
   - kandidat dalam legal hold.

   **Yang dihapus atau dikosongkan:**
   - email login (diganti `anonim-<id>@anonim.invalid`), nama, sandi, sesi, dan token;
   - profil, pendidikan, pengalaman, sertifikasi, keahlian, bahasa, tautan, dan proyek;
   - NIK dan klaim identitas;
   - dokumen (berkasnya dihapus dari penyimpanan) serta hasil dan berkas pembacaan CV;
   - kotak masuk, alamat tujuan pada log pengiriman, dan isi jawaban esai;
   - isi salinan profil di setiap lamaran (strukturnya tetap).

   **Yang tetap ada tanpa identitas:** lamaran, riwayat tahap, nilai, interview, dan audit.

   Snapshot lamaran dan pengiriman ujian hanya boleh diubah oleh transaksi yang menandai `ats.privacy_erasure`; penghapusan barisnya tetap ditolak trigger.
5. **Legal hold**: dipasang atau dilepas di halaman yang sama dengan alasan. Selama aktif, legal hold mencegah anonimisasi manual maupun retensi otomatis.
6. **Pembatasan dan pembekuan akun** (K-06): **Bekukan akun** untuk akun yang disalahgunakan (dipakai orang lain, pemalsuan identitas). Alasan wajib (10..500 karakter); sesi kandidat dicabut (`revoke_reason = 'account_frozen'`), login ditolak sampai **Aktifkan kembali akun**. Data tidak dihapus dan lamaran tidak berubah. Audit `privacy.account_frozen|unfrozen`. Permintaan pembatasan pemrosesan dicatat dan ditanggapi sebagai permintaan `restriction`; tindakan teknisnya (bekukan akun, legal hold, cabut persetujuan) dipilih petugas.
7. Bukti eksekusi: baris `data_subject_requests` (permintaan, verifikasi, tanggapan, hasil, penangan, waktu) dan entri audit `privacy.*` dengan pelaku, alasan, request ID.

Izin `privacy.manage` bawaannya hanya dimiliki Super Admin. Endpoint menolak pemegang izin ini bila scope-nya terbatas pada unit atau lowongan, karena data kandidat bersifat lintas unit. Organisasi dapat memberikannya lewat peran kustom dengan scope seluruh organisasi.

### Backup dan salinan

Data yang dihapus masih ada di backup sampai kedaluwarsa retensi backup. Saat restore, daftar penghapusan (dari audit) harus diterapkan ulang sebelum sistem dibuka (lihat `docs/operations/backup-restore.md`). Ekspor CSV kedaluwarsa 24 jam. Object storage: hapus juga versi lama bila versioning aktif.

## Keputusan legal/HR yang dibutuhkan

- Dasar pemrosesan per tujuan dan teks pemberitahuan privasi final.
- Teks persetujuan talent pool final dan masa simpan data talent pool.
- Masa retensi per kategori, legal hold, dan masa simpan backup.
- Siapa pejabat/fungsi pelindung data pribadi dan kanal permintaan subjek data.
- Tenggat tanggapan permintaan subjek data (`privacy.dsar_due_hours`, bawaan 72 jam) dan teks final versi persetujuan WhatsApp.
- Apakah NIK diperlukan sama sekali untuk tahap rekrutmen awal (minimisasi data).
- Kebijakan pemberitahuan nilai ujian kepada kandidat.
- Prosedur pemberitahuan insiden kebocoran (waktu, pihak yang dihubungi).
