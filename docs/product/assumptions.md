# Asumsi Produk dan Keputusan Terbuka

## Asumsi awal (berlaku sampai dikonfirmasi)

- Satu organisasi per instalasi, dengan beberapa unit dan lokasi.
- UI berbahasa Indonesia. Tanggal ditampilkan menurut zona organisasi (awal `Asia/Jakarta`); penyimpanan memakai `timestamptz`.
- Satu akun kandidat per identitas (NIK) terverifikasi secara internal.
- Verifikasi email hanya membuktikan akses ke email, bukan identitas.
- Satu lamaran per kandidat per publikasi lowongan (`unique(job_id, candidate_id)`). Bila posisi dibuka ulang, HR membuat publikasi baru; lamaran lama tetap di histori.
- Batas waktu ujian ketat, tanpa grace period.
- Pilihan jamak dinilai benar hanya bila seluruh himpunan jawaban cocok.
- Keputusan hiring tidak otomatis; workflow hanya memindahkan tahap, keputusan akhir butuh persetujuan manusia.

## Di luar asumsi dasar

Integrasi Dukcapil, SSO perusahaan, WhatsApp, proctoring video, dan keputusan hiring otomatis tidak termasuk. Tidak ada janji integrasi atau kontrak yang belum tersedia.

## Keputusan yang harus dikonfirmasi pelanggan

| Topik | Nilai sementara di sistem | Pemilik keputusan |
|---|---|---|
| Retensi data pelamar | Belum dihapus otomatis; pengaturan `retention.candidate_months` = 24 (belum dieksekusi) | HR + Legal |
| Kesempatan retake ujian | `max_attempts` per jadwal = 1 | HR |
| Akomodasi waktu | Extra time menit per peserta, diberikan examiner, teraudit | HR |
| Pemberitahuan nilai | Nilai dirilis manual, kandidat melihat status lulus/tidak + skor | HR |
| SLA dukungan | Belum ditetapkan | Manajemen + vendor |
| RPO / RTO | Contoh sasaran: RPO 15 menit, RTO 4 jam | TI pelanggan |
| Dasar pemrosesan data pribadi (UU PDP) | Belum ditetapkan | Legal |
| Volume event / kebutuhan Asynq | Outbox polling 1 detik | TI pelanggan |
| Peran yang wajib MFA | `MFA_REQUIRED_ROLES`, default produksi `super_admin,hr_admin` | Keamanan TI |
| Batas idle sesi | Staf 30 menit, kandidat 2 jam, absolut 12 jam | Keamanan TI |
| Batas laju (login 20/menit/IP, registrasi 10, umum 600) | Konfigurasi kode + Nginx `limit_req` | TI pelanggan (perhatikan NAT kantor) |
| Pemindai malware | `SCAN_COMMAND` (mis. ClamAV); tanpa pemindai dokumen tidak dapat diunduh | TI pelanggan |
| Kebijakan buka ulang posisi | Publikasi lowongan baru; lamaran lama tetap di histori | HR |
| Cooldown histori per track | 6 bulan untuk OPERATOR, STAFF, MT_S1_D4 dan setiap track tambahan sampai diatur (`history.cooldown_months.<KODE>`); pemicu Kuning = lamaran ditolak di track sama, apa pun tahapnya | HR |
| Syarat pendidikan | Opsional per lowongan; MT_S1_D4 wajib minimal S1/D4; IPK diperiksa pada riwayat yang memenuhi jenjang; jurusan tidak divalidasi otomatis | HR + User |
| Perangkat ujian | Per jadwal `any` atau `desktop_only` (layar minimal 1024 px, tanpa ponsel/tablet/layar sentuh utama); dicek saat mulai dan saat membuka ujian, tidak saat menyimpan jawaban. Mode "wajib ponsel" tidak disediakan | HR + TI pelanggan |
| PIN sesi ujian | Opsional per jadwal; 6 digit, berlaku bawaan 10 menit (1 sampai 120), diterbitkan peran berizin `exams.proctor` (HR Admin); hanya gerbang mulai; 10 tebakan per 10 menit per peserta | HR |
| Pengumuman resmi | Teks polos; sasaran semua/track/lowongan; tanpa batas akhir bila kosong; tampil di portal (dan halaman lowongan/akun untuk sasaran lowongan); sejak 2-10d dapat dikirim lewat email/WhatsApp saat terbit, hanya ke kandidat dengan lamaran berjalan pada sasaran (bukan semua akun terdaftar, karena itu butuh persetujuan pemasaran terpisah); HR Admin unit mana pun boleh membuat pengumuman umum/track | HR |
| Teks persetujuan talent pool | Sementara `2026-11-v1` (lihat `privacy.md`); teks itu sudah mencakup dihubungi tim rekrutmen untuk lowongan lain, yang kini dipakai staf (2-10d), jadi versi tidak dinaikkan | HR + Legal |
| Pemakai talent pool (2-10d) | HR Admin dan Recruiter (`talentpool.use`) melihat seluruh anggota pool organisasi tanpa batas unit; undangan hanya ke lowongan dalam scope. Pelanggan yang ingin pool per unit mencabut izin dari peran tertentu | HR + Legal |
| Definisi laporan MPP | Time-to-fill = hari kalender dari persetujuan PTK ke hire yang mengisi kursi terakhir (bukan hire terakhir bila melebihi headcount); terpenuhi dibatasi 100 %; PTK dihitung menurut tanggal persetujuan | HR |
| SLA persetujuan (BRD 4.4) | Jam kalender, bukan hari kerja (belum ada kalender libur); lamaran 48 jam bawaan (`approval.sla_hours.default`, dapat ditimpa per tahap workflow), PTK 48 jam (`approval.sla_hours.requisition`); Kuning 48 / Merah 72 menyusul bersama antrean Need Review (pekerjaan 2-2) | HR |
| Pengingat dan eskalasi | Sekali per entri tahap saat lewat SLA (tanpa pengingat berulang); eskalasi ke pemegang `approvals.escalation` di scope (seed: HR Admin unit dan Super Admin); penerima eskalasi tidak otomatis berhak memutus | HR |
| Delegasi approval | Maksimal 90 hari; lingkup lamaran, PTK, atau keduanya, opsional per unit; penerima ikut mendapat hak baca lamaran/PTK pemberi selama periode (tanpa buka NIK) | HR + Legal |
| Jalur integrasi HRIS (H1) | Berkas CSV + API tarik bertoken: HRIS mengambil data dan melaporkan hasil. Konektor dorong ke produk HRIS tertentu dan format Excel belum dibuat (butuh spesifikasi API/format HRIS pelanggan) | HR + TI |
| Kandidat yang dimigrasi (H2) | Hanya lamaran berstatus hired (sesudah gerbang offering). Status migrasi ditampilkan terpisah, tidak mengubah status lamaran | HR |
| Persetujuan batch (H3) | Batch dibuat HR (`hris.manage`) dan wajib disetujui orang lain (`hris.approve`, bawaan Super Admin; berikan ke peran kustom HR Manager) sebelum berkas/API tersedia. Membatalkan migrasi yang sudah tercatat juga `hris.approve` + alasan | HR |
| Data pribadi di berkas HRIS (H4) | Berkas/API memuat NIK, rekening, BPJS, NPWP lengkap karena HRIS/payroll membutuhkannya. Berkas tidak disimpan di server; setiap unduhan/tarikan diaudit dan dibatasi laju; tanpa Redis dan dengan `STRICT_SENSITIVE_LIMITS=true` (bawaan produksi) fitur ini menolak (503), sama dengan ekspor data pribadi. Instalasi yang memakai migrasi HRIS sebaiknya memakai Redis. Penyimpanan berkas di laptop HR menjadi tanggung jawab prosedur internal pelanggan | HR + TI + DPO |
| Sumber data rule workflow (R1) | Data kandidat dari snapshot profil saat melamar; perubahan profil sesudahnya tidak dipakai. Kategori histori dihitung ulang saat transisi (bisa berubah bila ada lamaran/no-show baru); hasil MCU = hasil terbaik yang masih berlaku | HR |
| Perhitungan fakta rule | Usia = tahun penuh pada tanggal zona waktu organisasi (lahir 29 Februari berulang tahun 1 Maret di tahun bukan kabisat). Lama pengalaman = bulan penuh (hari / 30,4375) dari periode yang digabung bila tumpang tindih; pengalaman tanpa tanggal selesai dan bukan pekerjaan saat ini tidak dihitung. Jenjang: D4 setara S1, "Lainnya" tidak diakui | HR |
| Domisili dan jurusan di rule (R4) | Teks bebas, dibandingkan tanpa membedakan huruf besar/kecil dan spasi; tanpa "mengandung" atau regex. Master kota/jurusan belum ada (usulan terpisah bila salah ketik sering terjadi) | HR |
| Format kolom HRIS | Mapping bawaan memakai nama field ATS. Nama kolom, urutan, dan field wajib disesuaikan dengan format impor HRIS pelanggan di *Pengaturan HRIS* sebelum dipakai | HR + TI |
| Konfirmasi offer (O1) | Kandidat menyetujui offer lewat centang + *Terima* (konfirmasi elektronik, tercatat di audit). Ini **bukan** tanda tangan elektronik tersertifikasi (TTE); kontrak PKWT/PKWTT tetap ditandatangani basah dan HR mencatat tanggal + nomor arsipnya. Integrasi TTE (PSrE) butuh keputusan Legal dan anggaran | HR + Legal |
| Persetujuan offer (O2) | Satu level, empat mata, izin `offers.approve` (bawaan Super Admin; berikan ke peran kustom HR Manager). Offer tampil di antrean *Persetujuan* dengan SLA tampilan saja, tanpa pengingat/eskalasi otomatis | HR |
| Gerbang HIRED (O3) | Tahap bertipe Offering hanya dapat dilanjutkan bila kontrak bertanda tangan tercatat, data karyawan tersimpan, dan semua tugas onboarding wajib selesai. Kandidat menolak offer tidak menolak lamaran otomatis | HR |
| Data karyawan (O4) | Form tetap: bank, nomor rekening, BPJS TK/Kesehatan, NPWP, ukuran seragam/sepatu, kontak darurat. Nomor rekening/BPJS/NPWP terenkripsi, tampil 4 digit terakhir; nomor lengkap hanya untuk payroll lewat `onboarding.reveal` + alasan. Unggah berkas (buku tabungan, kartu BPJS) belum tersedia | HR + Payroll |
| Isi template kontrak | Template contoh di seed hanya ilustrasi, bukan naskah hukum. Pasal PKWT/PKWTT (masa percobaan, perpanjangan, kompensasi akhir PKWT) wajib disusun dan diterbitkan Legal pelanggan sebelum dipakai | Legal |
| Data hasil MCU (BRD 7) | Disimpan: status kelayakan (fit / fit dengan pembatasan / tidak fit), ringkasan pembatasan maks 500 karakter, tanggal, masa berlaku, nomor surat klinik. Tidak disimpan: diagnosis dan berkas hasil laboratorium (tetap di arsip klinik/HR fisik). Bila User/HM perlu tahu pembatasan untuk penempatan, HR yang menyampaikan | HR + HSE + Legal |
| Gerbang MCU | Tahap bertipe MCU hanya dapat dilanjutkan dengan hasil fit/fit dengan pembatasan yang masih berlaku; tidak fit tidak menolak otomatis. Kriteria fit per jabatan ditetapkan klinik/HSE, bukan sistem | HR + HSE |
| Surat rujukan MCU | Halaman cetak di portal kandidat (bukan PDF), masa berlaku rujukan maks 90 hari sejak jadwal | HR |
| R-H4 temuan fisik | Belum diaktifkan: butuh pengesahan relevansi jabatan oleh HR/Legal/HSE (BRD 7.6) | HR + Legal + HSE |
| Approval PTK bertingkat (BRD 3.1) | Dua level tetap: HR lalu Manajemen; Manajemen wajib bila kebutuhan >= 10 orang (`requisition.mgmt_min_headcount`, 0 = tidak dipakai, 1 = semua PTK). Matriks kewenangan yang lebih rumit (level per nilai anggaran, per unit) di luar cakupan | HR + Manajemen |
| Pemutus level Manajemen | Bawaan hanya Super Admin (`requisitions.approve_mgmt`); pelanggan membuat peran kustom (mis. Manajer Pabrik) berisi izin itu dan menambahkan kunci perannya ke `MFA_REQUIRED_ROLES` | HR + TI |
| Kuota melebihi kebutuhan (B5) | Tidak ada pengecualian per lowongan: kebutuhan PTK ditambah lewat amandemen yang disetujui ulang, sehingga angka MPP tetap konsisten | HR |
| PKWT | Lama kontrak 1-60 bulan dicatat di PTK; ketentuan PKWT (pasal, perpanjangan, tanda tangan) ditetapkan di Offering/PKWT (2-6) bersama Legal | HR + Legal |
| Notifikasi perubahan lowongan (B6) | Perubahan JD/kualifikasi lowongan tayang dikabarkan ke pelamar yang masih berjalan; perubahan kuota hanya ke hiring manager PTK | HR |
| Need Review (BRD 4.2-4.4) | Kuning 48 jam (`history.review_sla_hours.KUNING`), Merah 72 jam (`.MERAH`), jam kalender; lamaran Kuning/Merah ditahan sampai diputus manusia; tidak ada lolos/gugur otomatis | HR |
| Pemutus Merah | Bawaan hanya Super Admin (`history.review_restricted`); pelanggan membuat peran kustom (mis. HR Manager) berisi izin itu **dan menambahkan kunci perannya ke `MFA_REQUIRED_ROLES`** karena peran kustom tidak otomatis wajib MFA | HR + Legal |
| Data eks-karyawan | Diisi HR manual/impor CSV (tanpa integrasi HRIS, lihat 2-7); NIK disimpan sebagai blind index + 4 digit terakhir saja; rotasi kunci blind index memerlukan impor ulang | HR + TI |
| Keberatan kandidat | Tenggat 14 hari (`objection.sla_days`); buka kembali lamaran hanya untuk penolakan otomatis/lewat review histori, maksimal 30 hari, lowongan masih terbit | HR + Legal |
| Koreksi NIK berapproval (UAT-16) | Diajukan HR Admin dengan bukti dokumen, diputus orang lain pemegang `identity.correct_approve` (bawaan Super Admin; pelanggan dapat memberikannya ke peran kustom HR Manager). Snapshot lamaran tetap NIK lama. NIK yang sudah dipakai akun lain tidak dikoreksi, melainkan diselesaikan lewat verifikasi identitas manual | HR + Legal |
| Tenggat permintaan subjek data (BRD 7.5) | 72 jam kalender sejak diajukan (`privacy.dsar_due_hours`, 24..720); salinan data untuk permintaan akses dapat diunduh kandidat 7 hari | Legal |
| Penyedia email dan status pengiriman (BRD 2.5, K-09) | Penyedia dipilih pelanggan; ATS menerima status lewat webhook format umum (adaptor format asli dibuat saat penyedia dipilih) atau dicatat manual oleh Super Admin untuk SMTP biasa. SPF/DKIM/DMARC dikerjakan TI pelanggan. Tidak ada janji email masuk Inbox | TI + HR |
| Kirim ulang email (K-02) | HR Admin mengirim ulang per kandidat dalam unitnya; tidak untuk email bertautan sekali pakai dan tidak ke penerima yang menandai spam. Fallback SMS/WhatsApp untuk pengingat H-1 tetap opsional (biaya penyedia dibayar perusahaan) | HR |
| Pembekuan akun (K-06) | Petugas `privacy.manage` membekukan akun yang disalahgunakan dengan alasan; sesi dicabut, data tetap; diaktifkan kembali dengan alasan | HR + Legal |

## Organisasi fiktif seed

**PT Arunika Daya Persada** (fiktif) dengan unit *Operasional Pabrik* dan *Teknologi Informasi*, lokasi Jakarta, Karawang, Surabaya. Seluruh nama orang, NIK, dan soal dalam seed adalah sintetis.
