<#
.SYNOPSIS
  Menerapkan lapisan demo manufaktur otomotif (tests\demo\demo-otomotif.mjs) ke stack demo yang sedang berjalan:
  identitas organisasi, lokasi Pabrik Subang, dan lowongan Operator, Staff, serta MT dari PTK yang disetujui.
  Hanya menyentuh database demo ats_demo_dev; database di .env tidak disentuh dan .env tidak diubah.
.PARAMETER OrgName
  Nama organisasi yang tampil di portal (bawaan: PT Cakrawala Otomotif Indonesia, fiktif).
.PARAMETER Brand
  Nama tampilan portal karier (bawaan: Cakrawala Karier).
.EXAMPLE
  powershell -ExecutionPolicy Bypass -File ops\windows\demo.ps1 start -Reset
  powershell -ExecutionPolicy Bypass -File ops\windows\demo-otomotif.ps1
#>
param([string]$OrgName = '', [string]$Brand = '')
. "$PSScriptRoot\common.ps1"

$DemoDb = 'ats_demo_dev'
$DemoDir = Join-Path $DataDir 'demo'
if (-not (Test-Path (Join-Path $DemoDir 'pids.json'))) { throw 'Stack demo belum berjalan. Jalankan dulu: demo.ps1 start -Reset' }
try { Invoke-RestMethod -Uri 'http://127.0.0.1:8100/readyz' -TimeoutSec 3 | Out-Null } catch { throw 'API demo (:8100) tidak menjawab. Jalankan dulu: demo.ps1 start -Reset' }

Import-DotEnv
if ([string]::IsNullOrWhiteSpace($env:SEED_PASSWORD)) { throw 'SEED_PASSWORD di .env wajib diisi.' }
# Sama dengan demo.ps1: database diarahkan ke ats_demo_dev hanya untuk proses ini.
$db = Get-DbParts ([regex]::Replace($env:DATABASE_URL, '^(postgres(?:ql)?://[^/]+/)[^?]+', "`${1}$DemoDb"))
if ($db.Db -ne $DemoDb) { throw "Database tujuan harus $DemoDb" }
$originFile = Join-Path $DemoDir 'public-origin.txt'
$env:ORIGIN = if (Test-Path $originFile) { (Get-Content -LiteralPath $originFile -Raw).Trim().TrimEnd('/') } else { 'http://localhost:4173' }
$env:API = 'http://127.0.0.1:8100/api/v1'
if ($OrgName) { $env:DEMO_ORG_NAME = $OrgName }
if ($Brand) { $env:DEMO_BRAND = $Brand }
$env:PGHOST = $db.Host
$env:PGPORT = $db.Port
$env:PGUSER = $db.User
$env:PGDATABASE = $DemoDb
$env:PGPASSWORD = $db.Pass

Write-Step "Lapisan demo otomotif ke $DemoDb"
try {
    Invoke-Checked 'node' @((Join-Path $Root 'tests\demo\demo-otomotif.mjs'))
} finally {
    Remove-Item Env:PGPASSWORD
}
Write-Ok "Selesai. Buka $($env:ORIGIN)"
