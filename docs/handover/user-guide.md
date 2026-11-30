# Panduan Pengguna per Peran

Semua layar berbahasa Indonesia, mendukung keyboard penuh dan layar ponsel. Waktu ditampilkan dalam zona organisasi (WIB).

## Kandidat

1. **Daftar** di `/daftar`: nama sesuai KTP, email, NIK (16 digit, disimpan terenkripsi, tampil tersamar), kata sandi minimal 10 karakter berisi huruf dan angka, persetujuan pemberitahuan privasi. Respons selalu "Pendaftaran diproses"; buka tautan verifikasi di email.
2. **Lengkapi profil** di *Profil*: telepon, tanggal lahir, kota, minimal satu pendidikan. Unggah CV/dokumen (PDF, DOCX, JPG, PNG, maks 5 MB). Dokumen bisa dibuka setelah lolos pemindaian keamanan.
   - **Talent pool** (bagian bawah *Profil*): centang *Saya setuju masuk talent pool* bila bersedia dihubungi untuk lowongan lain. Persetujuan ini terpisah dari lamaran, bawaannya tidak setuju, dan dapat dicabut kapan saja; setiap perubahan tercatat.
3. **Melamar**: buka lowongan, tekan *Lamar posisi ini*, konfirmasi. Profil saat itu disalin ke lamaran; perubahan profil berikutnya tidak mengubah lamaran yang sudah terkirim. Satu lamaran per lowongan. Bila lowongan mencantumkan *Syarat pendidikan* (misalnya minimal S1/D4 dan IPK minimal), syarat itu diperiksa dari riwayat pendidikan di profil Anda saat melamar. Bila belum terpenuhi, alasannya tampil dan lamaran tidak terkirim; perbarui riwayat pendidikan bila datanya keliru.
4. **Pantau** di *Lamaran saya* dan *Kotak masuk*. *Lamaran saya* juga menampilkan pengumuman resmi untuk lowongan yang Anda lamar; pengumuman umum tampil di portal karier. Lamaran aktif dapat *ditarik*; interview terjadwal ikut dibatalkan.
5. **Ujian** di menu *Ujian*: tekan *Mulai ujian* saat jadwal terbuka. Bila undangan berlabel *Wajib Laptop/PC (layar minimal 1024 px)*, buka dari Laptop/PC; dari ponsel atau tablet ujian tidak dapat dimulai atau dilanjutkan, dan jawaban yang sudah tersimpan tidak hilang. Bila berlabel *Memerlukan PIN sesi dari pengawas*, isi PIN 6 digit yang diumumkan pengawas sebelum menekan *Mulai ujian*; PIN tidak diperlukan lagi setelah ujian dimulai. Selama ujian:
   - Jawaban tersimpan otomatis. Label *Tersimpan pukul ...* berarti server sudah menerima.
   - *Menunggu koneksi* / *Jawaban hanya di perangkat*: jawaban belum diterima server. Tetap kerjakan; jawaban dikirim otomatis saat tersambung. Jangan menutup peramban.
   - Waktu dihitung server. Mengubah jam perangkat tidak menambah waktu.
   - Tombol *Masuk layar penuh* bersifat pilihan. Masuk dan keluar layar penuh, pindah tab, serta menyalin dan menempel teks dicatat untuk panitia.
   - Bila ada jawaban berbeda dari tab/perangkat lain, Anda diminta memilih versi yang dipakai.
   - *Selesai dan kirim* menampilkan jumlah soal belum dijawab dan ditandai ragu. Setelah dikirim, Anda mendapat **bukti penerimaan** (kode, waktu, jumlah dijawab). Simpan kodenya.
   - Bila waktu habis saat offline, jawaban terakhir yang diterima server yang dinilai. Ajukan keberatan ke tim rekrutmen dengan menyebut kode bukti.
   - Di perangkat bersama: keluar (logout) setelah selesai; draft lokal dihapus saat logout.
   - **Tes Kraepelin**: baca instruksi, coba *kolom latihan* bila perlu (tidak dinilai), lalu tekan *Mulai tes*. Jumlahkan dua angka berdekatan dari atas ke bawah dan ketik angka terakhir hasilnya (7 + 8 = 15, ketik 5) dengan tombol angka di layar atau keyboard. Setiap kolom berwaktu dan berpindah otomatis; kolom yang sudah lewat tidak dapat dibuka lagi. Setelah kolom terakhir, jawaban dikirim otomatis dan bukti penerimaan tampil.

## Recruiter

- *Lamaran*: daftar lamaran dalam unit/lowongan yang ditugaskan (filter status). Lamaran di luar akses tidak terlihat.
- *Detail lamaran*: data saat melamar, dokumen, histori tahap (pelaku, waktu, alasan), interview, scorecard, lamaran lain kandidat yang masih dalam akses Anda, dan *Kategori histori*. **Kuning: perlu ditinjau** berarti kandidat pernah ditolak di track yang sama dalam masa cooldown; alasannya mencantumkan tanggal, tahap, dan masa cooldown. Kategori ini hanya informasi: lamaran tidak ditolak otomatis dan tahapnya tidak berubah. Lamaran di luar akses Anda hanya tampil sebagai track dan tanggal.
- Tindakan: pindah tahap sesuai workflow (dengan catatan), *Tolak* (alasan wajib), *Jadwalkan interview* (zona waktu, interviewer; bentrok jadwal ditolak), *Jadwalkan ulang* / *Batalkan* (alasan wajib, kandidat diberi tahu), *Kirim pemberitahuan keputusan* setelah keputusan akhir (sekali).
- Bila muncul "sudah diubah orang lain", muat ulang lalu ulangi.

## HR Admin

Semua kemampuan recruiter dalam unitnya, ditambah:
- *Lowongan*: buat draft, terbitkan, tutup. Lowongan hanya dapat diterbitkan bila dibuat dari permintaan tenaga kerja yang sudah disetujui. Workflow mengikuti track: lowongan Management Trainee wajib memakai workflow track MT. *Pendidikan minimum* dan *IPK minimum* diisi saat lowongan dibuat dan tidak dapat diubah sesudahnya; lowongan Management Trainee wajib minimal S1/D4.
- *Pengumuman* (izin `announcements.manage`): buat draft (judul, isi teks biasa, sasaran semua/track/lowongan, periode tampil), *Terbitkan*, *Ubah* (juga setelah terbit, tercatat di audit), *Tarik* dengan alasan. Pengumuman tidak dapat dihapus. Sasaran lowongan hanya untuk lowongan dalam akses Anda. Pengumuman terjadwal muncul di portal paling lambat sekitar 30 detik setelah waktunya.
- *Detail lamaran* menampilkan status talent pool kandidat (setuju/tidak); status itu hanya dapat diubah kandidat.
- *Pengaturan*: masa cooldown histori per track (`history.cooldown_months.*`, bawaan 6 bulan). Perubahan beralasan, berversi, dan dapat dijadwalkan; nilai terjadwal baru berlaku pada waktunya.
- *Permintaan tenaga kerja*: setujui/tolak (tidak untuk permintaan sendiri).
- *Ujian*: *Buat jadwal* (paket, waktu buka/tutup, kesempatan, perangkat peserta, wajib PIN sesi), undang peserta dari lamaran di tahap Ujian (akomodasi waktu beralasan), pantau, *Rilis nilai* (memicu perpindahan tahap otomatis sesuai workflow, kecuali hasil Kraepelin yang wajib ditinjau dan dipindahkan manual; lihat *Hasil Kraepelin* di bagian Examiner). Jadwal *Wajib Laptop/PC* menyaring perangkat dari laporan browser, yang dapat dipalsukan; tetap awasi sesi penting.
- *PIN sesi* (jadwal yang mewajibkan PIN, izin `exams.proctor`): di monitor jadwal tekan *Terbitkan PIN*, umumkan PIN kepada peserta di ruang (PIN hanya tampil sekali). *Perpanjang PIN* untuk peserta terlambat dan *Ganti PIN* bila PIN tersebar wajib beralasan dan tercatat di audit. PIN kedaluwarsa tidak menghentikan peserta yang sudah mulai.
- *Workflow*: ubah draft, validasi, simulasi, terbitkan, aktifkan kembali versi lama (untuk lamaran baru).
- *Laporan*: funnel per kohort, ekspor funnel; *MPP Fulfillment per PTK* (PTK yang disetujui pada rentang tanggal: headcount, kuota, lamaran, kandidat unik, aktif, diterima, gap, persen terpenuhi, time-to-fill; filter track dan unit; ringkasan per track; ekspor CSV). Buka *Cara menghitung MPP* untuk definisi tiap angka; ekspor data pelamar (izin khusus, tidak tersedia saat Redis mati).
- *Tampilkan NIK* di detail lamaran: wajib alasan, tercatat di audit.
- *Audit*: catatan dalam unitnya.

## Hiring Manager

- Melihat lamaran lowongan yang ditugaskan, mengisi *penilaian interview* bila menjadi interviewer, *Setujui / Tidak setujui* pada tahap Persetujuan (tidak dapat menyetujui lamaran yang ia pindahkan sendiri ke tahap tersebut).
- Mengajukan *permintaan tenaga kerja*.

## Examiner

- *Bank soal*: buat bank, impor CSV dengan pratinjau (baris bermasalah ditandai), terbitkan versi paket. Perubahan soal membuat versi baru; ujian berjalan tidak terpengaruh.
- *Soal Kraepelin*: di bank soal, isi *Tambah soal Kraepelin* (instruksi, kolom, baris, detik per kolom). Terbitkan sebagai paket tersendiri lewat *Paket baru...*: paket Kraepelin hanya berisi satu soal itu dan durasinya minimal kolom x detik + 3 menit (minimal ditampilkan saat soal dipilih). Ambang lulus tidak dipakai.
- *Ujian*: monitoring jadwal; *Penilaian esai* memakai kode peserta (identitas disembunyikan). Regrade setelah rilis wajib alasan dan tidak memindahkan tahap lagi.
- *Hasil Kraepelin* (dari monitor jadwal, baris berlabel *Perlu ditinjau*): kecepatan, ketelitian, keajegan, ketahanan, kurva kerja dengan garis tren, dan tabel per kolom, tanpa identitas peserta. Angkanya mentah tanpa norma; tanda *Perlu ditinjau* (kecepatan tidak wajar, kolom diulang, durasi melebihi) bukan vonis kecurangan. Rilis nilai Kraepelin tidak memindahkan tahap lamaran: pindahkan manual setelah ditinjau.

## Super Admin

Lihat `admin-manual.md`.
