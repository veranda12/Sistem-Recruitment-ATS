import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-2 (BRD 4.2-4.5, UAT-13/19): HR mengimpor data eks-karyawan; kandidat yang cocok NIK-nya melamar dan
// lamarannya ditahan (Need Review Kuning); kandidat hanya melihat "Dalam verifikasi administrasi"; HR memutus dari detail.
// Kandidat lain yang ditolak mengajukan keberatan; HR menanggapi; kandidat membaca tanggapan.

test.describe.serial("histori Need Review dan keberatan", () => {
  const stamp = String(Date.now()).slice(-5);
  const nikEks = `32010145079${stamp}`;
  const emailEks = `eks.${stamp}@contoh.test`;
  const emailKeb = `keberatan.${stamp}@contoh.test`;
  let appEks = "";
  let appKeb = "";

  test("HR mengimpor data eks-karyawan lewat CSV (pratinjau lalu impor)", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Data eks-karyawan" }).click();
    await page.getByRole("button", { name: "Impor CSV" }).click();
    const dlg = page.getByRole("dialog");
    const csv = `nik;nama;tanggal_berakhir;alasan_berakhir;status_rehire\n${nikEks};Eks Karyawan ${stamp};2025-06-30;kontrak_habis;perlu_verifikasi\n123;NIK Salah;2025-06-30;resign;eligible\n`;
    await dlg.getByLabel("Berkas CSV").setInputFiles({ name: "eks.csv", mimeType: "text/csv", buffer: Buffer.from(csv) });
    await dlg.getByRole("button", { name: "Pratinjau" }).click();
    await expect(dlg.getByText("Pratinjau: 1 baru, 0 diperbarui, 0 tidak berubah, 1 galat.")).toBeVisible();
    await expect(dlg.getByText(/Baris 3 .*Galat \(NIK harus 16 digit angka\.\)/)).toBeVisible();
    await dlg.getByRole("button", { name: "Impor", exact: true }).click();
    await expect(page.getByText(/Impor selesai: 1 baru/)).toBeVisible();
    await dlg.getByRole("button", { name: "Tutup" }).click();
    const row = page.getByRole("listitem").filter({ hasText: `Eks Karyawan ${stamp}` });
    await expect(row).toContainText(`NIK ************${nikEks.slice(12)}`);
    await expect(row).toContainText("rehire perlu verifikasi");
    await expect(page.getByText(nikEks)).toHaveCount(0);
    await logout(page);
  });

  test("kandidat eks-karyawan melamar: ditahan, hanya melihat verifikasi administrasi", async ({ page }) => {
    const c = await candidateWithApplication(emailEks, nikEks, `Pelamar Eks ${stamp}`);
    appEks = c.applicationId;
    await login(page, emailEks);
    await page.goto(`/akun/lamaran/${appEks}`);
    await expect(page.getByText("Dalam verifikasi administrasi")).toBeVisible();
    await expect(page.getByText(/Kuning|R-H2|rehire/)).toHaveCount(0);
    // Ponsel 390 px tanpa geser horizontal.
    await page.setViewportSize({ width: 390, height: 844 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
    await page.setViewportSize({ width: 1440, height: 900 });
    await logout(page);
  });

  test("HR memutus Need Review dari detail lamaran; penahanan dilepas", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/persetujuan");
    await expect(page.getByRole("listitem").filter({ hasText: `Pelamar Eks ${stamp}` })).toContainText("Need Review Kuning");
    await page.goto(`/staf/lamaran/${appEks}`);
    const sec = page.getByRole("region", { name: "Need Review" });
    await expect(sec).toContainText("Kuning: perlu ditinjau");
    await expect(sec).toContainText("R-H2");
    await expect(sec).toContainText("rehire perlu verifikasi");
    await expect(page.getByText(/Lamaran ditahan untuk Need Review/)).toBeVisible();
    await sec.getByRole("button", { name: "Lanjutkan seleksi" }).click();
    await page.getByRole("dialog").getByLabel("Alasan keputusan").fill("Riwayat kerja diverifikasi, kontrak habis normal");
    await page.getByRole("dialog").getByRole("button", { name: "Konfirmasi" }).click();
    await expect(page.getByText("Penahanan dilepas, seleksi dilanjutkan.")).toBeVisible();
    await expect(sec).toContainText("Dilanjutkan");
    await expect(page.getByText(/Lamaran ditahan untuk Need Review/)).toHaveCount(0);
    await expect(page.getByRole("region", { name: "Tindakan" })).toBeVisible();
    await logout(page);
  });

  test("kandidat ditolak mengajukan keberatan; HR menanggapi; kandidat membaca tanggapan", async ({ page }) => {
    const c = await candidateWithApplication(emailKeb, `32010145079${String(Number(stamp) + 1).padStart(5, "0").slice(-5)}`, `Pelamar Keberatan ${stamp}`);
    appKeb = c.applicationId;
    const hr = await Api.login("hr.ops@arunika.example");
    const det = await hr.call("GET", `/applications/${appKeb}`);
    expect((await hr.call("POST", `/applications/${appKeb}/transitions`, { kind: "reject", reason: "Domisili di luar area", expectedVersion: det.body.version })).status).toBe(200);

    await login(page, emailKeb);
    await page.goto(`/akun/lamaran/${appKeb}`);
    await page.getByRole("button", { name: "Ajukan keberatan" }).click();
    await page.getByRole("dialog").getByLabel("Uraian").fill("Saya sudah pindah domisili ke Karawang sejak bulan lalu.");
    await page.getByRole("dialog").getByRole("button", { name: "Kirim keberatan" }).click();
    await expect(page.getByText("Keberatan terkirim. Tim rekrutmen akan meninjaunya.")).toBeVisible();
    await expect(page.getByRole("region", { name: "Keberatan" })).toContainText("Diterima");
    await logout(page);

    await login(page, "hr.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Keberatan kandidat" }).click();
    const item = page.getByRole("listitem").filter({ hasText: `Pelamar Keberatan ${stamp}` });
    await expect(item).toContainText("atas penolakan");
    await item.getByRole("button", { name: "Mulai tinjau" }).click();
    await expect(item).toContainText("Ditinjau");
    await item.getByRole("button", { name: "Selesaikan" }).click();
    const dlg = page.getByRole("dialog");
    await expect(dlg.getByText(/tidak dapat dibuka kembali/)).toBeVisible();
    await dlg.getByLabel("Keputusan").selectOption("dismissed");
    await dlg.getByLabel("Tanggapan untuk kandidat").fill("Syarat domisili dinilai saat melamar; silakan melamar lowongan berikutnya.");
    await dlg.getByRole("button", { name: "Simpan" }).click();
    await expect(page.getByText("Keberatan diselesaikan; kandidat diberi tahu.")).toBeVisible();
    await logout(page);

    await login(page, emailKeb);
    await page.goto(`/akun/lamaran/${appKeb}`);
    await expect(page.getByRole("region", { name: "Keberatan" })).toContainText("Syarat domisili dinilai saat melamar");
    await expect(page.getByRole("button", { name: "Ajukan keberatan" })).toBeVisible();
  });
});
