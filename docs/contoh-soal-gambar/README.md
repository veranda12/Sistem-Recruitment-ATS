# Contoh soal bergambar (figural) orisinal

Tiga soal pola sederhana buatan sendiri untuk mencoba fitur gambar soal (pekerjaan 1-3c). **Bukan** soal CFIT: soal CFIT asli berhak cipta dan harus disediakan klien/psikolognya beserta lisensinya. Gambar di folder ini boleh dipakai bebas untuk demo dan pelatihan.

| Soal | Gambar pertanyaan | Opsi | Kunci |
|---|---|---|---|
| 1. Deret jumlah titik (1, 2, 3, ?) | `1-soal.png` | `1-opsi-a.png` sampai `1-opsi-d.png` | B (empat titik) |
| 2. Rotasi panah 90 derajat searah jarum jam (atas, kanan, bawah, ?) | `2-soal.png` | `2-opsi-a.png` sampai `2-opsi-d.png` | B (kiri) |
| 3. Ukuran persegi bertambah (kecil, sedang, besar, ?) | `3-soal.png` | `3-opsi-a.png` sampai `3-opsi-d.png` | C (terbesar) |

## Cara memakai

1. Masuk sebagai examiner, buka *Bank soal*, buat atau buka bank (mis. "Figural").
2. Di bagian *Gambar soal*, unggah kelima belas gambar. Setiap gambar mendapat token `[gambar:<id>]` (tombol *Salin*).
3. Isi CSV impor dengan token tersebut, ganti `<...>` dengan token hasil unggah:

```
jenis;pertanyaan;opsi;kunci;bobot
tunggal;Gambar mana yang melanjutkan pola? <1-soal>;<1-opsi-a>|<1-opsi-b>|<1-opsi-c>|<1-opsi-d>;B;1
tunggal;Gambar mana yang melanjutkan pola? <2-soal>;<2-opsi-a>|<2-opsi-b>|<2-opsi-c>|<2-opsi-d>;B;1
tunggal;Gambar mana yang melanjutkan pola? <3-soal>;<3-opsi-a>|<3-opsi-b>|<3-opsi-c>|<3-opsi-d>;C;1
```

4. *Pratinjau* lalu *Impor*. Token yang tidak menunjuk gambar di bank yang sama ditolak. Terbitkan paket seperti biasa; pengacakan opsi aman karena kunci mengikuti opsi asli.

Gambar dibangkitkan dengan program kecil berbasis pustaka standar Go (garis, lingkaran, persegi) pada 2026-12-01.
