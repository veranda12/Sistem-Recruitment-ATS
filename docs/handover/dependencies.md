# Inventaris Dependency dan Lisensi

Dihasilkan oleh `node ops/tools/dependency-inventory.mjs` pada 2026-12-03 di atas commit `2df792c`. Berkas ini dan SBOM `docs/handover/sbom.cdx.json` (CycloneDX 1.5) dibangun dari daftar komponen yang sama. Hanya dependency yang ikut ke artefak produksi: Go = paket yang terhubung ke binary target linux/amd64 (termasuk pustaka standar go1.26.11), npm = dependency produksi frontend. Tool pengembangan (Vite, TypeScript, Playwright, ESLint, Vitest, sqlc, k6) tidak ikut terdistribusi. Setiap artefak rilis (`ops/linux/build-release.sh`) memuat SBOM-nya sendiri, `sbom.cdx.json`.

Font: Plus Jakarta Sans (paket `@fontsource/plus-jakarta-sans`), lisensi SIL Open Font License 1.1, di-self-host. Tidak ada library komersial, SDK berbayar, license server, atau telemetri eksternal di dalam artefak.

## Ringkasan

| Ekosistem | Jumlah | Lisensi |
|---|---|---|
| Go | 42 | BSD-3-Clause: 11, MIT: 23, Apache-2.0: 5, BSD-2-Clause: 1, MPL-2.0: 2 |
| npm (produksi) | 49 | OFL-1.1: 1, MIT: 47, 0BSD: 1 |

Butir "PERIKSA MANUAL" wajib ditinjau sebelum serah terima. Tidak ada klaim kelayakan hukum; tinjauan akhir oleh Legal pelanggan. Hasil pindai kerentanan dan triasenya ada di `docs/handover/vapt-readiness.md`.

## Komponen yang dipasang terpisah (tidak dibundel)

| Komponen | Peran | Lisensi | Catatan |
|---|---|---|---|
| PostgreSQL 17 | Wajib, basis data | PostgreSQL License (permisif) | - |
| Nginx | Wajib di Linux, reverse proxy TLS | BSD-2-Clause | - |
| Valkey 8 (disarankan) atau Redis | Opsional, cache/limiter/antrean CV | Valkey: BSD-3-Clause. Redis <= 7.2: BSD-3-Clause; Redis 7.4: RSALv2/SSPLv1; Redis 8.x: RSALv2/SSPLv1/AGPLv3 | PERIKSA MANUAL: skrip dev Windows memakai Redis 8.10.3; untuk produksi pakai Valkey agar tetap permisif |
| ClamAV (clamd) | Disarankan, pemindai malware unggahan | GPL-2.0 | Dipanggil sebagai proses terpisah (SCAN_COMMAND), tidak di-link |
| Poppler (pdftotext, pdfinfo, pdftoppm) | Opsional, pembaca CV | GPL-2.0 atau GPL-3.0 | Dipanggil sebagai proses terpisah, tidak di-link |
| Tesseract OCR 5 | Opsional, OCR CV hasil pindai | Apache-2.0 | - |
| LibreOffice (soffice) | Opsional, konversi CV DOC/DOCX | MPL-2.0 | Dipanggil sebagai proses terpisah |
| Ollama + model | Opsional (bawaan mati), interpretasi AI lokal | Ollama: MIT. Model: lisensi per model | PERIKSA MANUAL: lisensi model yang dipasang (AI_OLLAMA_MODEL) |
| Server SMTP | Wajib untuk email | Layanan milik pelanggan | Biaya mengikuti penyedia pelanggan |
| WhatsApp Business Platform | Belum tersambung | Layanan Meta/BSP | Berbayar per percakapan bila diaktifkan |

## Go

| Paket | Versi | Lisensi |
|---|---|---|
| github.com/beorn7/perks | v1.0.1 | MIT |
| github.com/cespare/xxhash/v2 | v2.3.0 | MIT |
| github.com/dgryski/go-rendezvous | v0.0.0-20200823014737-9f7001d12a5f | MIT |
| github.com/gabriel-vasile/mimetype | v1.4.3 | MIT |
| github.com/gin-contrib/sse | v0.1.0 | MIT |
| github.com/gin-gonic/gin | v1.10.1 | MIT |
| github.com/go-playground/locales | v0.14.1 | MIT |
| github.com/go-playground/universal-translator | v0.18.1 | MIT |
| github.com/go-playground/validator/v10 | v10.20.0 | MIT |
| github.com/golang-migrate/migrate/v4 | v4.18.3 | MIT |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/hashicorp/errwrap | v1.1.0 | MPL-2.0 |
| github.com/hashicorp/go-multierror | v1.1.1 | MPL-2.0 |
| github.com/hibiken/asynq | v0.26.0 | MIT |
| github.com/jackc/pgerrcode | v0.0.0-20220416144525-469b46aa5efa | MIT |
| github.com/jackc/pgpassfile | v1.0.0 | MIT |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| github.com/jackc/pgx/v5 | v5.9.2 | MIT |
| github.com/jackc/puddle/v2 | v2.2.2 | MIT |
| github.com/leodido/go-urn | v1.4.0 | MIT |
| github.com/mattn/go-isatty | v0.0.20 | MIT |
| github.com/munnerz/goautoneg | v0.0.0-20191010083416-a7dc8b61c822 | BSD-3-Clause |
| github.com/pelletier/go-toml/v2 | v2.2.2 | MIT |
| github.com/prometheus/client_golang | v1.22.0 | Apache-2.0 |
| github.com/prometheus/client_model | v0.6.1 | Apache-2.0 |
| github.com/prometheus/common | v0.62.0 | Apache-2.0 |
| github.com/prometheus/procfs | v0.15.1 | Apache-2.0 |
| github.com/redis/go-redis/v9 | v9.14.1 | BSD-2-Clause |
| github.com/robfig/cron/v3 | v3.0.1 | MIT |
| github.com/spf13/cast | v1.10.0 | MIT |
| github.com/ugorji/go/codec | v1.2.12 | MIT |
| go.uber.org/atomic | v1.7.0 | MIT |
| golang.org/x/crypto | v0.58.0 | BSD-3-Clause |
| golang.org/x/image | v0.47.0 | BSD-3-Clause |
| golang.org/x/net | v0.62.0 | BSD-3-Clause |
| golang.org/x/sync | v0.25.0 | BSD-3-Clause |
| golang.org/x/sys | v0.50.0 | BSD-3-Clause |
| golang.org/x/text | v0.44.0 | BSD-3-Clause |
| golang.org/x/time | v0.14.0 | BSD-3-Clause |
| google.golang.org/protobuf | v1.36.10 | BSD-3-Clause |
| gopkg.in/yaml.v3 | v3.0.1 | Apache-2.0 |
| std | go1.26.11 | BSD-3-Clause |

## npm (produksi)

| Paket | Versi | Lisensi |
|---|---|---|
| @floating-ui/core | 1.8.0 | MIT |
| @floating-ui/dom | 1.8.0 | MIT |
| @floating-ui/react-dom | 2.1.9 | MIT |
| @floating-ui/utils | 0.2.12 | MIT |
| @fontsource/plus-jakarta-sans | 5.2.6 | OFL-1.1 |
| @radix-ui/primitive | 1.1.2 | MIT |
| @radix-ui/react-arrow | 1.1.7 | MIT |
| @radix-ui/react-collection | 1.1.7 | MIT |
| @radix-ui/react-compose-refs | 1.1.2 | MIT |
| @radix-ui/react-context | 1.1.2 | MIT |
| @radix-ui/react-dialog | 1.1.14 | MIT |
| @radix-ui/react-direction | 1.1.1 | MIT |
| @radix-ui/react-dismissable-layer | 1.1.10 | MIT |
| @radix-ui/react-dropdown-menu | 2.1.15 | MIT |
| @radix-ui/react-focus-guards | 1.1.2 | MIT |
| @radix-ui/react-focus-scope | 1.1.7 | MIT |
| @radix-ui/react-id | 1.1.1 | MIT |
| @radix-ui/react-menu | 2.1.15 | MIT |
| @radix-ui/react-popper | 1.2.7 | MIT |
| @radix-ui/react-portal | 1.1.9 | MIT |
| @radix-ui/react-presence | 1.1.4 | MIT |
| @radix-ui/react-primitive | 2.1.3 | MIT |
| @radix-ui/react-roving-focus | 1.1.10 | MIT |
| @radix-ui/react-slot | 1.2.3 | MIT |
| @radix-ui/react-tabs | 1.1.12 | MIT |
| @radix-ui/react-use-callback-ref | 1.1.1 | MIT |
| @radix-ui/react-use-controllable-state | 1.2.2 | MIT |
| @radix-ui/react-use-effect-event | 0.0.2 | MIT |
| @radix-ui/react-use-escape-keydown | 1.1.1 | MIT |
| @radix-ui/react-use-layout-effect | 1.1.1 | MIT |
| @radix-ui/react-use-rect | 1.1.1 | MIT |
| @radix-ui/react-use-size | 1.1.1 | MIT |
| @radix-ui/rect | 1.1.1 | MIT |
| @types/react | 19.1.8 | MIT |
| @types/react-dom | 19.1.6 | MIT |
| aria-hidden | 1.2.6 | MIT |
| cookie | 1.1.1 | MIT |
| detect-node-es | 1.1.0 | MIT |
| qrcode-generator | 1.4.4 | MIT |
| react | 19.1.0 | MIT |
| react-dom | 19.1.0 | MIT |
| react-remove-scroll | 2.7.2 | MIT |
| react-remove-scroll-bar | 2.3.8 | MIT |
| react-router | 7.18.7 | MIT |
| react-style-singleton | 2.2.3 | MIT |
| set-cookie-parser | 2.7.3 | MIT |
| tslib | 2.9.1 | 0BSD |
| use-callback-ref | 1.3.3 | MIT |
| use-sidecar | 1.1.3 | MIT |
