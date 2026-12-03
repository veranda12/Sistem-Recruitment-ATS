# Deliverability email dan status penyedia

Pekerjaan 2-10 bagian c (BRD 2.5, K-02, K-09, UAT-11). Email adalah kanal utama. ATS tidak menjanjikan email masuk Inbox; yang dijamin adalah status yang terukur, kirim ulang per kandidat, dan laporan per template.

## Dua status per pengiriman

| Kolom | Isi | Sumber |
|---|---|---|
| `email_deliveries.status` | Hasil kirim ATS ke server SMTP: `pending`, `sent`, `failed` (dicoba lagi otomatis), `ambiguous` (proses terhenti di antara kirim dan catat; cek log SMTP sebelum mengirim ulang) | Worker |
| `email_deliveries.provider_status` | Status dari penyedia: `deferred` < `delivered` < `bounced` < `complaint`. Hanya naik peringkat, sehingga event yang datang terlambat tidak menurunkan status | Webhook penyedia atau dicatat manual |

Rincian setiap laporan tersimpan append-only di `email_delivery_events`. Kode bounce disimpan hanya bila berpola `[A-Za-z0-9._:-]{1,40}`. Untuk teks diagnostik, hanya kode SMTP diperluas yang diambil (mis. `5.1.1`), karena teks diagnostik penyedia sering memuat alamat email penerima.

## Prasyarat domain (keputusan dan pekerjaan TI pelanggan)

Langkah-langkah ini dikerjakan di DNS dan panel penyedia, bukan di ATS.

1. Pakai domain milik perusahaan untuk `SMTP_FROM` (mis. `rekrutmen@karier.perusahaan.co.id`). Jangan memakai domain penyedia gratis.
2. **SPF**: tambahkan `include:` penyedia ke record TXT domain pengirim.
3. **DKIM**: pasang kunci publik dari panel penyedia sebagai record TXT/CNAME. Pastikan status di panel "verified".
4. **DMARC**: mulai dari `v=DMARC1; p=none; rua=mailto:<kotak laporan>`. Naikkan ke `quarantine` setelah 2-4 minggu laporan bersih.
5. Verifikasi dengan mengirim email uji ke kotak Gmail, lalu buka "Show original". Ketiganya harus `PASS`.

## Webhook status penyedia

| Hal | Nilai |
|---|---|
| Endpoint | `POST https://<PUBLIC_ORIGIN>/api/v1/integrations/email-events` |
| Autentikasi | `Authorization: Bearer atse_...`, atau Basic (nama pengguna bebas, sandi = token) untuk penyedia yang hanya mendukung kredensial di URL |
| Token | Komunikasi -> *Token webhook status email* (izin `credentials.manage`). Token tampil sekali, hanya hash yang disimpan, cabut berlaku seketika. Token HRIS (`atsh_`) ditolak di endpoint ini, dan token ini ditolak di API HRIS |
| Batas | 100 event per kiriman, 600 kiriman/menit per token |
| Format | `{"events":[{"eventId":"...","messageId":"<id@ats.local>","type":"delivered|deferred|bounced|complaint","code":"5.1.1","occurredAt":"2026-12-02T08:00:00Z"}]}` |
| Pencocokan | `messageId` = header `Message-ID` email yang dikirim ATS (`<event-id>-<template>@ats.local>`) |
| Respons | `200 {"accepted","duplicate","unknown"}`. Event yang sama (`eventId`) dicatat sekali, jadi kiriman ulang webhook aman. `messageId` asing dihitung `unknown`, bukan galat. Satu event tidak sah = `422` tanpa efek apa pun |

Format di atas adalah format umum. Penyedia belum dipilih (keputusan pelanggan), jadi adaptor format asli dibuat saat penyedia dipilih, atau dijembatani relay kecil (fungsi serverless, n8n). Pemetaan awal di bawah **wajib dicek ulang** terhadap dokumentasi penyedia saat integrasi:

| Penyedia | Sumber `messageId` | Pemetaan `type` |
|---|---|---|
| Amazon SES (lewat SNS) | `mail.commonHeaders.messageId` | `Delivery` -> delivered, `DeliveryDelay` -> deferred, `Bounce` -> bounced, `Complaint` -> complaint |
| Mailgun | `event-data.message.headers.message-id` | `delivered` -> delivered, `failed` sementara -> deferred, `failed` permanen -> bounced, `complained` -> complaint |
| Brevo | `message-id` | `delivered` -> delivered, `deferred`/`soft_bounce` -> deferred, `hard_bounce` -> bounced, `spam` -> complaint |

## Tanpa webhook (SMTP biasa)

Bounce datang sebagai email balasan otomatis (DSN) ke kotak pengirim. Petugas Super Admin membuka Komunikasi -> baris email -> **Catat status**, lalu memilih status dan kode (mis. `5.1.1`). Pencatatan ini diaudit (`notify.provider_status_recorded`).

## Kirim ulang

| Dari | Izin | Cakupan |
|---|---|---|
| Detail lamaran -> *Riwayat email* | `deliveries.resend` (bawaan HR Admin per unit) | Email ke kandidat lamaran itu |
| Komunikasi | `settings.manage` | Email apa pun (kandidat atau staf) |

- Kirim ulang merender email dari event asal ke alamat email akun **saat ini**. Bila kandidat sudah memperbaiki alamatnya, email baru menuju alamat baru.
- Kirim ulang tidak menggandakan inbox portal maupun WhatsApp. Hasilnya baris baru dengan `resend_of` dan `resent_by`, diaudit `notify.resend_requested`.
- Ditolak bila:
  - Templatenya bertautan sekali pakai (`verify_email`, `password_reset`): kandidat memakai *Kirim ulang verifikasi* atau *Lupa sandi*.
  - Pengiriman masih `pending`, atau sudah ada kirim ulang yang diantre.
  - Penerima menandai email sebagai spam (`complaint`): hubungi kandidat lewat kanal lain.
  - Akun penerima sudah dianonimkan.

## Laporan (K-09)

Komunikasi -> **Ringkasan per template** (7/30/90 hari) menampilkan per template dan kanal: total, terkirim, gagal/rekonsiliasi, diterima, bounce (persen dari terkirim), spam, dan kirim ulang. Ringkasan dibaca dari `email_deliveries`, jadi histori tetap ada walau email kandidat dianonimkan (alamat diganti `anonim`).

## Gejala dan tindakan

| Gejala | Tindakan |
|---|---|
| Webhook `401 integration_unauthorized` | Token salah, dicabut, atau memakai token HRIS. Buat token baru di Komunikasi |
| Banyak `unknown` di respons webhook | Penyedia mengirim ID internalnya sendiri, bukan header `Message-ID`. Perbaiki pemetaan di adaptor |
| Bounce `5.1.1` berulang dari satu kandidat | Alamat salah. Minta kandidat memperbaiki email di akun, lalu **Kirim ulang** |
| Persen bounce satu template > 5% | Periksa SPF/DKIM/DMARC dan daftar alamat. Jangan mengirim ulang massal |
