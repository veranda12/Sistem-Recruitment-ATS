# Template UAT

Isi oleh penguji pelanggan di lingkungan staging. Hasil: Lulus / Gagal / Tidak diuji. Untuk Gagal, cantumkan langkah, hasil aktual, kode permintaan (requestId dari pesan error), dan screenshot.

| No | Peran | Skenario | Langkah ringkas | Hasil diharapkan | Hasil | Catatan / requestId |
|---|---|---|---|---|---|---|
| 1 | HR Admin | Terbitkan lowongan | Lowongan -> Buat lowongan: pilih unit, lalu permintaan tenaga kerja yang disetujui (wajib; track mengikuti permintaan) -> Terbitkan; coba unit yang belum punya permintaan disetujui | Lowongan dari permintaan tampil di portal, filter unit/lokasi bekerja; formulir menolak simpan tanpa permintaan (tombol nonaktif) dan menampilkan petunjuk bila unit belum punya permintaan disetujui | | |
| 2 | Kandidat | Daftar dan verifikasi | /daftar -> email -> tautan | Email terverifikasi, NIK tampil tersamar | | |
| 3 | Kandidat | Profil sekali, dua lamaran | Lengkapi profil, lamar 2 lowongan | 2 lamaran, snapshot tidak berubah saat profil diubah | | |
| 4 | Recruiter | Proses lamaran | Pindah ke Ujian dengan catatan | Histori mencatat pelaku dan alasan | | |
| 5 | HR Admin | Undang ujian | Ujian -> jadwal -> Undang | Kandidat menerima undangan | | |
| 6 | Kandidat | Ujian di ponsel dengan koneksi putus | Mulai, jawab, mode pesawat, jawab, sambung lagi, kirim | Label "hanya di perangkat" lalu "tersimpan"; bukti penerimaan | | |
| 7 | Examiner | Nilai esai | Penilaian esai | Identitas tersembunyi, nilai akhir dihitung | | |
| 8 | HR Admin | Rilis nilai | Rilis nilai | Lamaran berpindah: lulus -> Interview, kurang -> Ditolak, esai pending -> Review | | |
| 9 | Recruiter | Interview | Jadwalkan, jadwal ulang (zona WITA), batalkan | Bentrok ditolak; kandidat diberi tahu waktu lama/baru | | |
| 10 | Hiring Manager | Persetujuan | Isi penilaian, Setujui | Status Diterima | | |
| 11 | Recruiter | Pemberitahuan keputusan | Kirim pemberitahuan | Kandidat menerima "Hasil seleksi", tidak bisa dikirim dua kali | | |
| 12 | Kandidat | Tarik lamaran | Tarik lamaran | Status Ditarik, interview dibatalkan | | |
| 13 | HR Admin | Audit | Audit -> application. | Pelaku, tindakan, alasan, waktu tercatat | | |
| 14 | Super Admin | Akses | Cabut peran recruiter | Recruiter ditolak pada permintaan berikutnya | | |
| 15 | Super Admin | MFA | Aktifkan verifikasi dua langkah | Login meminta kode; kode pemulihan bekerja sekali | | |
| 16 | HR Admin | Laporan | Laporan + ekspor funnel | Angka sama dengan dashboard; tautan unduh kedaluwarsa | | |
| 17 | Semua | Aksesibilitas | Navigasi keyboard, zoom 200%, ponsel 360 px | Semua tindakan terjangkau, tanpa scroll horizontal | | |
| 18 | Kandidat | Syarat pendidikan MT | Profil D3, buka lowongan Management Trainee (minimal S1/D4), lamar | Syarat tampil di lowongan; lamaran ditolak dengan alasan jenjang; ubah profil ke S1 lalu lamar berhasil | | |
| 19 | HR Admin | Cooldown histori (BRD UAT-03) | Kandidat ditolak di track Operator lalu melamar Operator lagi; ubah cooldown di Pengaturan | Detail lamaran menampilkan Kuning beserta alasan; perubahan cooldown mengubah kategori dan tercatat di riwayat pengaturan; lamaran tidak berubah status | | |
| 20 | Kandidat + HR Admin | Ujian wajib Laptop/PC (BRD UAT-09) | HR membuat jadwal *Wajib Laptop/PC*, undang kandidat; kandidat buka dari ponsel, lalu dari laptop; coba *Lanjutkan ujian* dari ponsel | Label kebijakan tampil sebelum mulai; ponsel ditolak dengan instruksi tanpa memakai kesempatan; laptop dapat mulai; melanjutkan dari ponsel ditolak, jawaban tetap aman; penolakan tercatat di audit | | |
| 21 | HR Admin + Kandidat | PIN sesi dan perpanjangan (BRD UAT-10) | Jadwal wajib PIN; HR terbitkan PIN; kandidat isi PIN salah lalu benar; biarkan PIN kedaluwarsa, perpanjang dengan alasan; ganti PIN | PIN salah/kedaluwarsa ditolak dengan pesan jelas; PIN benar memulai ujian; peserta yang sudah mulai tidak terganggu; perpanjangan dan penggantian beralasan tercatat di audit; PIN lama tidak berlaku | | |
| 22 | HR Admin + Publik + Kandidat | Pengumuman bertarget (BRD UAT-23, sebagian) | Buat pengumuman track Operator, terbitkan; buka portal di desktop dan ponsel; buat pengumuman untuk satu lowongan; kandidat pelamar lowongan itu membuka *Lamaran saya*; tarik pengumuman | Pengumuman tampil sesuai sasaran dan periode; isi berisi tag HTML tampil sebagai teks; kandidat lain tidak melihat pengumuman lowongan; setelah ditarik tidak tampil, tetapi tetap ada di daftar staf beserta alasan dan audit | | |
| 23 | Kandidat + HR Admin | Opt-in talent pool (BRD 7.5) | Kandidat centang lalu cabut talent pool, muat ulang; HR membuka detail lamaran kandidat | Bawaan tidak tercentang; status bertahan setelah muat ulang; HR melihat status saja dan tidak dapat mengubahnya; riwayat persetujuan ikut dalam ekspor data privasi | | |
| 24 | HR Admin | Laporan MPP per PTK (BRD Bab 6 no. 1) | Siapkan PTK disetujui dengan lowongan dan pelamar (sebagian diterima); buka Laporan, filter track dan unit; ekspor MPP | Angka per PTK sesuai hitungan manual (gap tidak negatif, persen tidak di atas 100, time-to-fill kosong bila belum penuh); PTK unit lain tidak tampil; CSV berisi angka yang sama | | |
| 25 | Hiring Manager + Recruiter | Delegasi approval (BRD UAT-05) | HM membuat delegasi persetujuan lamaran ke recruiter 3 hari; recruiter membuka *Persetujuan* dan menyetujui lamaran; HM mencabut delegasi | Item tampil dengan keterangan atas nama HM; keputusan sah dan riwayat menyebut atas nama siapa; audit mencatat pembuatan dan pencabutan; setelah dicabut recruiter tidak dapat memutus | | |
| 26 | HR Admin + Hiring Manager | SLA dan eskalasi (BRD UAT-06) | Lamaran di tahap Persetujuan dibiarkan melewati SLA (atur SLA tahap 1 jam di workflow untuk uji) | Penyetuju menerima email pengingat, HR Admin menerima email eskalasi dan melihat tab *Tereskalasi*; lamaran tidak berpindah tahap dan tidak berubah status; audit `approval.sla_breached` sekali | | |
| 27 | HR Admin + Kandidat | Need Review Kuning (BRD 4.2, UAT-13 sebagian) | Impor CSV eks-karyawan berstatus rehire perlu verifikasi; kandidat dengan NIK itu melamar; recruiter mencoba memindahkan tahap; HR memutus *Lanjutkan seleksi* | Kandidat melihat *Dalam verifikasi administrasi* tanpa alasan; pemindahan tahap ditolak sampai diputus; keputusan beralasan tercatat di audit; seleksi berlanjut | | |
| 28 | Super Admin / peran HR Manager | Restricted Review Merah (BRD 4.2) | Data eks-karyawan disiplin terverifikasi; kandidat melamar; HR Admin membuka kasus; pemegang izin Merah memutus | HR Admin melihat catatan disamarkan dan tidak dapat memutus; pemutus Merah melihat catatan + bukti; penolakan hanya setelah alasan tercatat | | |
| 29 | Recruiter + Kandidat | No-show (BRD UAT-20) | Catat tidak hadir interview dengan alasan sakit, lalu kandidat lain tanpa konfirmasi; keduanya melamar lagi di track sama | Lamaran tidak ditolak otomatis; alasan sakit tidak memicu review; tanpa konfirmasi memicu Need Review Kuning untuk klarifikasi | | |
| 30 | Kandidat + HR Admin | Keberatan (BRD UAT-19) | Kandidat yang ditolak otomatis oleh hasil ujian mengajukan keberatan; HR mengabulkan dan membuka kembali; kandidat lain yang ditolak manual mengajukan keberatan dan ditolak | Kasus masuk antrean dengan tenggat; tanggapan terlihat dan dikirim ke kandidat; lamaran otomatis dibuka kembali ke tahap semula; penolakan manual tidak dapat dibuka kembali; semua tercatat di audit | | |
| 31 | QA | 500 NIK dummy (BRD K-11, UAT-13) | Jalankan `historyseed -run uat1 -n 500 -out hasil.csv` di database UAT | 500 kandidat campuran track dan kategori; kolom *sesuai* bernilai ya untuk semua baris; tidak ada duplikasi akun | | |

Penandatanganan: nama, peran, tanggal, keputusan (diterima / diterima dengan catatan / ditolak).
