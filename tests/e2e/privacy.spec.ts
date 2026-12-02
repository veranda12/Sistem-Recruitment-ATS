import { expect, test } from "@playwright/test";
import { readFileSync } from "node:fs";
import { Api, candidateWithApplication, verifiedCandidate } from "./api";
import { login, logout } from "./helpers";

// Permintaan subjek data: cari kandidat, legal hold, lalu anonimisasi dengan konfirmasi email.
test("privasi data: legal hold dan anonimisasi", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const email = `privasi.${stamp}@contoh.test`;
  const { applicationId } = await candidateWithApplication(email, `32010145076${stamp}`, `Kandidat Privasi ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const d = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "reject", reason: "Tidak memenuhi syarat", expectedVersion: d.body.version })).status).toBe(200);

  await login(page, "admin@arunika.example");
  await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Privasi data" }).click();
  await expect(page.getByRole("region", { name: "Retensi data pelamar" })).toContainText("Anonimisasi otomatis mati");
  await page.getByLabel("Email kandidat").fill(email);
  await page.getByRole("button", { name: "Cari" }).click();
  await expect(page.getByText(`Kandidat Privasi ${stamp}`)).toBeVisible();
  await expect(page.getByRole("link", { name: "Unduh data (JSON)" })).toBeVisible();

  await page.getByRole("button", { name: "Pasang legal hold" }).click();
  await page.getByRole("dialog").getByLabel("Alasan").fill("Pemeriksaan internal");
  await page.getByRole("dialog").getByRole("button", { name: "Simpan" }).click();
  await expect(page.getByText(/Legal hold sejak .*: Pemeriksaan internal/)).toBeVisible();
  await page.getByRole("button", { name: "Lepas legal hold" }).click();
  await page.getByRole("dialog").getByLabel("Alasan").fill("Pemeriksaan selesai");
  await page.getByRole("dialog").getByRole("button", { name: "Simpan" }).click();
  await expect(page.getByRole("button", { name: "Pasang legal hold" })).toBeVisible();

  await page.getByRole("button", { name: "Anonimkan data" }).click();
  const dlg = page.getByRole("dialog", { name: `Anonimkan data Kandidat Privasi ${stamp}?` });
  await dlg.getByLabel("Dasar penghapusan").fill("Permintaan subjek data nomor DSR-E2E");
  await dlg.getByLabel(`Ketik ulang email ${email}`).fill("bukan@contoh.test");
  await dlg.getByRole("button", { name: "Anonimkan permanen" }).click();
  await expect(dlg.getByText(/Ketik ulang email kandidat/)).toBeVisible();
  await dlg.getByLabel(`Ketik ulang email ${email}`).fill(email);
  await dlg.getByRole("button", { name: "Anonimkan permanen" }).click();
  // Email lama tidak lagi ditemukan karena akun sudah dianonimkan.
  await expect(page.getByText("Tidak ada kandidat dengan email tersebut.")).toBeVisible();
});

// Hak subjek data (UAT-21): kandidat mengajukan akses dari portal, petugas memproses dari antrean, kandidat mengunduh salinannya.
test("privasi data: permintaan akses dari portal sampai unduh salinan", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const email = `dsar.${stamp}@contoh.test`;
  await verifiedCandidate(email, `32010145079${stamp}`, `Kandidat DSAR ${stamp}`);

  await login(page, email);
  await page.getByRole("link", { name: "Privasi dan data saya" }).click();
  await expect(page.getByRole("heading", { name: "Privasi dan data saya" })).toBeVisible();
  await expect(page.getByText(/^Disetujui sejak .*\. Disetujui saat mendaftar\.$/)).toBeVisible();
  await page.getByLabel("Jenis permintaan").selectOption({ label: "Akses dan salinan data" });
  await page.getByLabel("Uraian permintaan").fill("Mohon salinan seluruh data saya di portal ini.");
  await page.getByRole("button", { name: "Kirim permintaan" }).click();
  await expect(page.getByText("Diterima, menunggu diproses")).toBeVisible();
  await logout(page);

  await login(page, "admin@arunika.example");
  await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Privasi data" }).click();
  const queue = page.getByRole("region", { name: "Antrean permintaan hak subjek data" });
  await queue.getByRole("listitem").filter({ hasText: email }).getByRole("button", { name: "Buka" }).click();
  const detail = page.getByRole("region", { name: "Permintaan dan persetujuan kandidat" });
  await expect(detail).toContainText(`Kandidat DSAR ${stamp}`);
  await expect(detail).toContainText("Email terverifikasi.");
  await detail.getByRole("button", { name: "Mulai proses" }).click();
  await expect(detail.getByText("Sedang diproses")).toBeVisible();
  await detail.getByRole("button", { name: "Tandai dipenuhi" }).click();
  const dlg = page.getByRole("dialog", { name: "Penuhi permintaan: Akses dan salinan data" });
  await dlg.getByLabel("Tanggapan untuk kandidat").fill("Salinan data tersedia di halaman Privasi akun Anda selama 7 hari.");
  await dlg.getByRole("button", { name: "Simpan" }).click();
  await expect(detail.getByText("Selesai", { exact: true })).toBeVisible();
  await logout(page);

  await login(page, email);
  await page.goto("/akun/privasi");
  await expect(page.getByText("Salinan data tersedia di halaman Privasi akun Anda selama 7 hari.")).toBeVisible();
  const dl = page.waitForEvent("download");
  await page.getByRole("link", { name: /Unduh salinan data/ }).click();
  const file = await (await dl).path();
  const data = JSON.parse(readFileSync(file, "utf8"));
  expect(data.data.permintaan_data).toHaveLength(1);
  expect(data.data.persetujuan.length).toBeGreaterThanOrEqual(1);
});
