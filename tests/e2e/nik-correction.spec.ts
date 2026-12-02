import { expect, test } from "@playwright/test";
import { candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Koreksi NIK berapproval empat mata (UAT-16): HR mengajukan dari detail lamaran, Super Admin memutus di Persetujuan,
// data saat melamar tetap memakai NIK lama.
test("koreksi NIK: diajukan HR, disetujui orang lain, snapshot tetap", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const email = `koreksi.nik.${stamp}@contoh.test`;
  const { applicationId } = await candidateWithApplication(email, `32010145073${stamp}`, `Kandidat Koreksi ${stamp}`);

  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/lamaran/${applicationId}`);
  const section = page.getByRole("region", { name: "Koreksi NIK" });
  await expect(section).toContainText("Belum pernah dikoreksi.");
  await section.getByRole("button", { name: "Ajukan koreksi NIK" }).click();
  const dlg = page.getByRole("dialog", { name: "Ajukan koreksi NIK" });
  await dlg.getByLabel("NIK baru").fill("320101450739999");
  await dlg.getByLabel("Alasan koreksi").fill("Salah ketik dua digit saat mendaftar");
  await dlg.getByLabel("Dokumen yang diperiksa").fill("KTP asli diperiksa di meja verifikasi berkas");
  await dlg.getByRole("button", { name: "Ajukan" }).click();
  await expect(dlg.getByText("NIK harus 16 digit angka.")).toBeVisible();
  await dlg.getByLabel("NIK baru").fill("3201014507399999");
  await dlg.getByRole("button", { name: "Ajukan" }).click();
  await expect(section.getByText("Menunggu persetujuan")).toBeVisible();
  await expect(section).toContainText(`************${stamp.slice(-4)} menjadi ************9999`);
  await logout(page);

  await login(page, "admin@arunika.example");
  await page.goto("/staf/persetujuan");
  const row = page.getByRole("listitem").filter({ hasText: `Koreksi NIK Kandidat Koreksi ${stamp}` });
  await expect(row).toContainText("menjadi ************9999");
  await row.getByRole("button", { name: "Setujui koreksi" }).click();
  await expect(row).toHaveCount(0);
  await page.goto(`/staf/lamaran/${applicationId}`);
  await expect(page.getByRole("region", { name: "Koreksi NIK" }).getByText("Disetujui", { exact: true })).toBeVisible();
  // Data saat melamar tetap NIK lama (histori utuh).
  await expect(page.locator("dd").filter({ hasText: `************${stamp.slice(-4)}` })).toBeVisible();
});
