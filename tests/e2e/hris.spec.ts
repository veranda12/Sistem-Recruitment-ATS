import { expect, request, test } from "@playwright/test";
import { login, logout } from "./helpers";

// Pekerjaan 2-7 (BRD 7.7, K-10, UAT-14): menu Migrasi HRIS per peran, editor mapping kolom (Super Admin), token
// integrasi yang tampil sekali dan dapat dicabut, serta perilaku API tarik tanpa limiter global (Redis).
// Alur batch -> persetujuan empat mata -> berkas/API -> hasil per item diuji di test integrasi (TestHRISMigrationFlow,
// TestHRISFailedThenRetryAndManual) karena lamaran hired butuh ujian dan offer lengkap.

const BASE = "http://localhost:15173";

test("menu Migrasi HRIS hanya untuk pemegang izin HRIS; daftar siap menunjukkan kekurangan data dan batch tak lengkap ditolak utuh", async ({ page }) => {
  await login(page, "rekruter.ops@arunika.example");
  const navRec = page.getByRole("navigation", { name: "Menu back office" });
  await expect(navRec.getByRole("link", { name: "Lamaran" })).toBeVisible();
  await expect(navRec.getByRole("link", { name: "Migrasi HRIS" })).toHaveCount(0);
  await logout(page);

  await login(page, "hr.ops@arunika.example");
  const nav = page.getByRole("navigation", { name: "Menu back office" });
  await expect(nav.getByRole("link", { name: "Pengaturan HRIS" })).toHaveCount(0);
  await nav.getByRole("link", { name: "Migrasi HRIS" }).click();
  await expect(page.getByRole("heading", { name: "Migrasi HRIS", level: 1 })).toBeVisible();
  await expect(page.getByText("Belum ada batch migrasi.")).toBeVisible();
  await expect(page.getByRole("button", { name: /Buat batch/ })).toBeDisabled();
  const siap = page.getByRole("region", { name: "Siap dimigrasi" });
  await expect(siap.getByText(/Belum ada kandidat diterima|Data lengkap|Belum lengkap/).first()).toBeVisible();
  const kurang = siap.getByRole("listitem").filter({ hasText: "Belum lengkap" });
  if ((await kurang.count()) === 0) {
    // Spec ini dijalankan sendiri: belum ada lamaran hired di DB E2E.
    await expect(page.getByText("Belum ada kandidat diterima yang menunggu migrasi.")).toBeVisible();
  } else {
    // Suite penuh: decision.spec.ts menerima kandidat lewat workflow standar tanpa offer dan data karyawan, sehingga
    // kandidat itu tampil dengan daftar kekurangan dan batch yang memuatnya ditolak utuh (validasi semua-atau-tidak).
    const item = kurang.first();
    await expect(item).toContainText("************");
    await expect(item).toContainText("Nomor rekening belum terisi.");
    await item.getByRole("checkbox").check();
    await siap.getByRole("button", { name: "Buat batch (1)" }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByRole("button", { name: "Buat batch" }).click();
    await expect(dlg.getByRole("alert")).toContainText("Batch tidak dibuat");
    await expect(dlg.getByRole("alert")).toContainText("Nomor rekening belum terisi.");
    await dlg.getByRole("button", { name: "Batal" }).click();
    await expect(page.getByText("Belum ada batch migrasi.")).toBeVisible();
  }
  await logout(page);
});

test("Super Admin mengubah mapping kolom; kesalahan ditunjukkan per baris dan versi naik", async ({ page }) => {
  await login(page, "admin@arunika.example");
  await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Pengaturan HRIS" }).click();
  const sec = page.getByRole("region", { name: "Mapping kolom" });
  await expect(sec.getByLabel("Nama kolom NIK")).toBeVisible();
  const before = (await sec.getByText(/^(Memakai mapping bawaan|Versi \d+)/).textContent()) ?? "";

  // Nama kolom ganda ditolak server dengan nomor baris.
  await sec.getByLabel("Nama kolom NIK").fill("ref");
  await sec.getByLabel("Alasan perubahan").fill("Menyesuaikan format impor HRIS");
  await sec.getByRole("button", { name: "Simpan mapping" }).click();
  await expect(sec.getByRole("alert")).toContainText("Nama kolom sama dengan baris 1");

  await sec.getByLabel("Nama kolom NIK").fill("NO_KTP");
  await sec.getByRole("button", { name: "Hapus kolom Ukuran sepatu" }).click();
  await sec.getByRole("button", { name: "Simpan mapping" }).click();
  await expect(page.getByText("Mapping disimpan. Batch berikutnya memakai format ini.")).toBeVisible();
  await expect(sec.getByLabel("Nama kolom NIK")).toHaveValue("NO_KTP");
  await expect(sec.getByRole("button", { name: "Hapus kolom Ukuran sepatu" })).toHaveCount(0);
  const after = (await sec.getByText(/^Versi \d+/).textContent()) ?? "";
  expect(after).not.toBe(before);
  await expect(sec.getByRole("button", { name: "Hapus kolom Referensi migrasi (kunci idempotensi)" })).toHaveCount(0);
  await logout(page);
});

test("token integrasi tampil sekali, API menolak token salah, token dicabut berlaku seketika", async ({ page }) => {
  await login(page, "admin@arunika.example");
  await page.goto("/staf/pengaturan-hris");
  const sec = page.getByRole("region", { name: "Token integrasi HRIS" });
  const name = `HRIS Uji ${String(Date.now()).slice(-5)}`;
  await sec.getByLabel("Nama klien").fill(name);
  await sec.getByRole("button", { name: "Buat token" }).click();
  const shown = sec.getByLabel("Token baru");
  await expect(shown).toContainText(/^atsh_[A-Za-z0-9_-]{43}$/);
  const token = (await shown.textContent()) ?? "";
  await sec.getByRole("button", { name: "Sudah disalin" }).click();
  await expect(sec.getByLabel("Token baru")).toHaveCount(0);
  const row = sec.getByRole("listitem").filter({ hasText: name });
  await expect(row).toContainText(`akhiran ${token.slice(-4)}`);
  await expect(row).toContainText("Aktif");
  await expect(page.getByText(token)).toHaveCount(0);

  // Tanpa Redis dan STRICT_SENSITIVE_LIMITS=true (bawaan): token sah diterima, tetapi data pribadi tidak dilepas (503).
  const hris = await request.newContext({ baseURL: BASE });
  const bad = await hris.get("/api/v1/integrations/hris/items", { headers: { Authorization: "Bearer atsh_salah" } });
  expect(bad.status()).toBe(401);
  expect((await bad.json()).error.code).toBe("integration_unauthorized");
  const ok = await hris.get("/api/v1/integrations/hris/items", { headers: { Authorization: `Bearer ${token}` } });
  expect(ok.status()).toBe(503);

  await row.getByRole("button", { name: "Cabut" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Cabut token" }).click();
  await expect(page.getByText(`Token ${name} dicabut.`)).toBeVisible();
  await expect(row).toContainText("Dicabut");
  const revoked = await hris.get("/api/v1/integrations/hris/items", { headers: { Authorization: `Bearer ${token}` } });
  expect(revoked.status()).toBe(401);
  await hris.dispose();
  await logout(page);
});
