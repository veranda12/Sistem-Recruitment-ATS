import { expect, test } from "@playwright/test";
import { candidateWithApplication, type Api } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-6 (BRD 2.4, 3.5, 8.5, K-07, UAT-07): HR membuat offer dari template terbit; Super Admin menyetujui
// (empat mata); kandidat membaca dokumen dengan NIK miliknya, menerima secara elektronik, dan mengisi data karyawan;
// HR melihat data tersamar, menyelesaikan checklist, dan mencatat kontrak bertanda tangan; recruiter hanya melihat
// status; template kontrak berversi dengan penerbit berbeda. Gerbang tahap offering diuji di TestOfferFlowOnboardingAndGate.

const iso = (days: number) => {
  const d = new Date(Date.now() + days * 24 * 3600 * 1000);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 10);
};

async function setAddress(api: Api, name: string) {
  const p = await api.call("GET", "/me/profile");
  const put = await api.call("PUT", "/me/profile", {
    fullName: name, phone: "081234567890", birthDate: "1999-04-12", city: "Karawang", address: "Jl. Uji Coba No. 7", summary: "",
    education: [{ level: "SMK", institution: "SMK Negeri 1 Karawang", major: "Mesin", startYear: 2014, endYear: 2017, gpa: null }],
    experiences: [], certifications: [], version: p.body.version,
  });
  expect(put.status).toBe(200);
}

test.describe.serial("Offering dan onboarding", () => {
  const stamp = String(Date.now()).slice(-5);
  const email = `offer.${stamp}@contoh.test`;
  const name = `Pelamar Offer ${stamp}`;
  const nik = `32030145078${stamp}`;
  let appId = "";
  let cand: Api;

  test("HR membuat offer; data profil yang kurang ditampilkan jelas", async ({ page }) => {
    const c = await candidateWithApplication(email, nik, name);
    appId = c.applicationId;
    cand = c.api;
    await login(page, "hr.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const sec = page.getByRole("region", { name: "Offering" });
    await expect(sec).toContainText("Belum ada offer berjalan");
    await sec.getByRole("button", { name: "Buat offer" }).click();
    const dlg = page.getByRole("dialog");
    await expect(dlg.getByLabel("Jenis perjanjian kerja")).toHaveValue("pkwt");
    await dlg.getByLabel("Lama kontrak (bulan)").fill("12");
    await dlg.getByLabel("Tanggal mulai bekerja").fill(iso(30));
    await dlg.getByLabel("Batas jawaban kandidat").fill(iso(7));
    await dlg.getByLabel("Ketentuan yang disetujui").fill("Gaji pokok grade 2A Rp 5.400.000; tunjangan shift; BPJS.");
    await dlg.getByRole("button", { name: "Buat offer" }).click();
    await expect(dlg.getByText(/alamat kandidat di profil/)).toBeVisible();
    await setAddress(cand, name);
    await dlg.getByRole("button", { name: "Buat offer" }).click();
    await expect(page.getByText("Offer dibuat dan menunggu persetujuan.")).toBeVisible();
    await expect(sec).toContainText("Menunggu persetujuan");
    await sec.getByRole("button", { name: "Lihat offer" }).click();
    await sec.getByRole("button", { name: "Lihat dokumen" }).click();
    await expect(sec).toContainText(`NIK: ************${nik.slice(-4)}`);
    await expect(sec.getByRole("button", { name: "Setujui dan terbitkan" })).toHaveCount(0);
    await logout(page);
  });

  test("Super Admin menyetujui dari antrean persetujuan", async ({ page }) => {
    await login(page, "admin@arunika.example");
    await page.goto("/staf/persetujuan");
    const item = page.getByRole("listitem").filter({ hasText: "Offering" }).filter({ hasText: name });
    await item.getByRole("link").click();
    const sec = page.getByRole("region", { name: "Offering" });
    await sec.getByRole("button", { name: "Lihat offer" }).click();
    await sec.getByRole("button", { name: "Setujui dan terbitkan" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Setujui dan terbitkan" }).click();
    await expect(page.getByText("Offer disetujui dan terkirim ke kandidat.")).toBeVisible();
    await expect(sec).toContainText("Terbit, menunggu jawaban kandidat");
    await logout(page);
  });

  test("kandidat membaca dokumen dengan NIK miliknya, menerima, dan mengisi data karyawan (390 px)", async ({ page }) => {
    await login(page, email);
    await page.goto(`/akun/lamaran/${appId}`);
    const offer = page.getByRole("region", { name: "Penawaran kerja" });
    await expect(offer).toContainText(`NIK: ${nik}`);
    await expect(offer).toContainText("Gaji pokok grade 2A");
    const terima = offer.getByRole("button", { name: "Terima penawaran" });
    await expect(terima).toBeDisabled();
    await offer.getByLabel(/bukan tanda tangan elektronik tersertifikasi/).check();
    await terima.click();
    await expect(page.getByText(/Penawaran diterima; lengkapi data karyawan/)).toBeVisible();
    await page.setViewportSize({ width: 390, height: 844 });
    const form = page.getByRole("article", { name: "Data karyawan" });
    await form.getByLabel("Nama bank").fill("Bank Contoh");
    await form.getByLabel("Nama pemilik rekening").fill(name);
    await form.getByLabel("Nomor rekening").fill("1234 5678 9012");
    await form.getByLabel("Ukuran seragam").selectOption("L");
    await form.getByLabel("Nama kontak darurat").fill("Ibu Uji");
    await form.getByLabel("Telepon kontak darurat").fill("081298765432");
    await form.getByRole("button", { name: "Simpan data karyawan" }).click();
    await expect(page.getByText("Data karyawan tersimpan.")).toBeVisible();
    await expect(form).toContainText("Tersimpan: ****9012");
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
    await page.setViewportSize({ width: 1440, height: 900 });
    await logout(page);
  });

  test("HR melihat data tersamar, menyelesaikan checklist, dan mencatat tanda tangan; recruiter hanya status", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const sec = page.getByRole("region", { name: "Offering" });
    await sec.getByRole("button", { name: "Lihat data onboarding" }).click();
    await expect(sec).toContainText("Bank Contoh");
    await expect(sec).toContainText("****9012");
    await expect(sec).not.toContainText("123456789012");
    await expect(sec.getByRole("button", { name: "Buka nomor lengkap untuk payroll" })).toHaveCount(0);
    const wajib = sec.getByRole("checkbox", { name: /\(wajib\)$/ });
    const n = await wajib.count();
    expect(n).toBe(5);
    for (let i = 0; i < n; i++) {
      await wajib.nth(i).click();
      await expect(wajib.nth(i)).toBeChecked();
    }
    await sec.getByRole("button", { name: "Lihat offer" }).click();
    await sec.getByRole("button", { name: "Catat kontrak bertanda tangan" }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByLabel("Nomor arsip kontrak").fill(`ARS/PKWT/${stamp}`);
    await dlg.getByRole("button", { name: "Simpan" }).click();
    await expect(page.getByText("Kontrak bertanda tangan tercatat.")).toBeVisible();
    await expect(sec).toContainText("Kontrak ditandatangani");
    await logout(page);

    await login(page, "rekruter.ops@arunika.example");
    await page.goto(`/staf/lamaran/${appId}`);
    const rsec = page.getByRole("region", { name: "Offering" });
    await expect(rsec).toContainText("Kontrak ditandatangani");
    await expect(rsec.getByRole("button", { name: "Lihat offer" })).toHaveCount(0);
    await expect(page.getByText(/Gaji pokok grade 2A/)).toHaveCount(0);
    await logout(page);
  });

  test("template kontrak: HR menyunting draf dengan pratinjau, Super Admin menerbitkan versi baru", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Template kontrak" }).click();
    await page.getByRole("button", { name: "Ubah draf PKWTT Semua track" }).click();
    const dlg = page.getByRole("dialog");
    const body = dlg.getByLabel("Isi template");
    await body.fill(`${await body.inputValue()}\nPasal 4. Kerahasiaan ${stamp}. Upah {{gaji}}.`);
    await dlg.getByRole("button", { name: "Pratinjau" }).click();
    await expect(dlg.getByText(/\{\{gaji\}\} tidak dikenal/)).toBeVisible();
    await body.fill((await body.inputValue()).replace(" Upah {{gaji}}.", ""));
    await dlg.getByRole("button", { name: "Pratinjau" }).click();
    const pv = dlg.getByRole("region", { name: "Pratinjau template" });
    await expect(pv).toContainText(`Pasal 4. Kerahasiaan ${stamp}.`);
    await expect(pv).toContainText("Nadia Pratama");
    await dlg.getByRole("button", { name: "Simpan draf" }).click();
    await expect(page.getByText(/Draf template disimpan/)).toBeVisible();
    const row = page.getByRole("listitem").filter({ hasText: "PKWTT · Semua track" });
    await expect(row).toContainText("Draf berubah, belum terbit");
    await expect(row.getByRole("button", { name: "Terbitkan" })).toHaveCount(0);
    await logout(page);

    await login(page, "admin@arunika.example");
    await page.goto("/staf/template-kontrak");
    const arow = page.getByRole("listitem").filter({ hasText: "PKWTT · Semua track" });
    await arow.getByRole("button", { name: "Terbitkan" }).click();
    await expect(page.getByText(/PKWTT \(Semua track\) versi \d+ terbit/)).toBeVisible();
    await expect(arow).not.toContainText("Draf berubah");
    await logout(page);
  });
});
