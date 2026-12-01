import { expect, test } from "@playwright/test";
import { candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-5 (BRD tahap 4, 7, 8.5, UAT-22): HR membuat rujukan MCU; kandidat melihat dan dapat mencetak surat rujukan
// (tanpa hasil); HR mencatat hasil tanpa diagnosis; recruiter hanya melihat status; HR mengelola klinik.
// Gerbang tahap bertipe mcu diuji di test integrasi (TestMcuReferralResultAndGate).

const pad = (n: number) => String(n).padStart(2, "0");
const localInput = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
const dateInput = (d: Date) => localInput(d).slice(0, 10);

test.describe.serial("MCU", () => {
  const stamp = String(Date.now()).slice(-5);
  const email = `mcu.${stamp}@contoh.test`;
  let appId = "";

  test("HR membuat rujukan MCU dari detail lamaran", async ({ page }) => {
    const c = await candidateWithApplication(email, `32030145079${stamp}`, `Pelamar MCU ${stamp}`);
    appId = c.applicationId;
    await login(page, "hr.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const sec = page.getByRole("region", { name: "MCU" });
    await expect(sec).toContainText("Belum dijadwalkan");
    await sec.getByRole("button", { name: "Buat rujukan MCU" }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByLabel(/^Klinik/).selectOption({ label: "Klinik Sehat Arunika Karawang (Karawang)" });
    await expect(dlg.getByText(/Instruksi bawaan: Datang puasa 10 jam/)).toBeVisible();
    const when = new Date(Date.now() + 3 * 24 * 3600 * 1000);
    when.setHours(8, 0, 0, 0);
    await dlg.getByLabel("Jadwal MCU").fill(localInput(when));
    await dlg.getByLabel("Rujukan berlaku sampai").fill(dateInput(new Date(when.getTime() + 7 * 24 * 3600 * 1000)));
    await dlg.getByRole("button", { name: "Buat rujukan" }).click();
    await expect(page.getByText("Rujukan MCU dibuat; kandidat menerima email dan surat rujukan.")).toBeVisible();
    await expect(sec).toContainText("Dijadwalkan");
    await expect(sec.getByRole("button", { name: "Buat rujukan MCU" })).toHaveCount(0);
    await logout(page);
  });

  test("kandidat melihat surat rujukan yang dapat dicetak, tanpa geser horizontal di 390 px", async ({ page }) => {
    await login(page, email);
    await page.goto(`/akun/lamaran/${appId}`);
    const surat = page.getByRole("region", { name: "Surat rujukan MCU" });
    await expect(surat).toContainText("Klinik Sehat Arunika Karawang");
    await expect(surat).toContainText("Jl. Industri Raya No. 12");
    await expect(surat).toContainText("Datang puasa 10 jam");
    await expect(surat.getByRole("button", { name: "Cetak surat rujukan" })).toBeVisible();
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(surat).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
    await page.setViewportSize({ width: 1440, height: 900 });
    await logout(page);
  });

  test("HR mencatat hasil fit dengan pembatasan; recruiter hanya melihat status; kandidat tidak melihat hasil", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const sec = page.getByRole("region", { name: "MCU" });
    await sec.getByRole("button", { name: "Lihat rincian MCU" }).click();
    await expect(sec).toContainText("akses ini tercatat di audit");
    await sec.getByRole("button", { name: "Catat hasil" }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByLabel("Status kelayakan").selectOption("fit_restricted");
    await dlg.getByRole("button", { name: "Simpan hasil" }).click();
    await expect(dlg.getByText(/wajib menyebut pembatasannya/)).toBeVisible();
    await dlg.getByLabel("Ringkasan pembatasan").fill("Tidak bekerja di ketinggian");
    await dlg.getByLabel("Nomor surat hasil dari klinik").fill(`KSA/MCU/${stamp}`);
    await dlg.getByRole("button", { name: "Simpan hasil" }).click();
    await expect(page.getByText("Hasil MCU tercatat.")).toBeVisible();
    // Detail lamaran dimuat ulang (status gerbang berubah); membuka rincian lagi tercatat sebagai akses baru di audit.
    await expect(sec).toContainText("Syarat MCU terpenuhi");
    await sec.getByRole("button", { name: "Lihat rincian MCU" }).click();
    await expect(sec).toContainText("Fit dengan pembatasan · pembatasan: Tidak bekerja di ketinggian");
    await logout(page);

    await login(page, "rekruter.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const rsec = page.getByRole("region", { name: "MCU" });
    await expect(rsec).toContainText("Syarat MCU terpenuhi");
    await expect(rsec.getByRole("button", { name: "Lihat rincian MCU" })).toHaveCount(0);
    await expect(page.getByText(/Tidak bekerja di ketinggian/)).toHaveCount(0);
    await logout(page);

    await login(page, email);
    await page.goto(`/akun/lamaran/${appId}`);
    await expect(page.getByRole("region", { name: "Surat rujukan MCU" })).toContainText("hasil diterima tim rekrutmen");
    await expect(page.getByText(/ketinggian|Fit dengan pembatasan/)).toHaveCount(0);
    await logout(page);
  });

  test("HR menambah dan menonaktifkan klinik MCU", async ({ page }) => {
    const nama = `Klinik Uji ${stamp}`;
    await login(page, "hr.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Klinik MCU" }).click();
    await page.getByRole("button", { name: "Tambah klinik" }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByLabel("Nama klinik").fill(nama);
    await dlg.getByLabel("Alamat").fill("Jl. Uji Coba No. 9");
    await dlg.getByLabel("Kota").fill("Bekasi");
    await dlg.getByRole("button", { name: "Simpan" }).click();
    await expect(page.getByText("Klinik disimpan.")).toBeVisible();
    const row = page.getByRole("listitem").filter({ hasText: nama });
    await expect(row).toContainText("Aktif");
    await row.getByRole("button", { name: `Ubah ${nama}` }).click();
    await page.getByRole("dialog").getByLabel(/Klinik aktif/).uncheck();
    await page.getByRole("dialog").getByRole("button", { name: "Simpan" }).click();
    await expect(row).toContainText("Nonaktif");
    await logout(page);
  });
});
