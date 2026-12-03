import { expect, test } from "@playwright/test";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { e2eEnv } from "../../frontend/playwright.config";
import { candidateWithApplication, verifiedCandidate } from "./api";
import { login } from "./helpers";

// Pekerjaan 2-10 bagian d: talent pool dipakai staf (cari + undang melamar) dan pengumuman dikirim lewat email.

async function mailWith(to: string, subject: string, timeoutMs = 20_000) {
  const dir = e2eEnv.MAIL_DIR!;
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    for (const f of readdirSync(dir).filter((x) => x.endsWith(".eml"))) {
      const body = readFileSync(join(dir, f), "utf8");
      if (body.includes(`To: ${to}`) && body.includes(`Subject: ${subject}`)) return body;
    }
    await new Promise((r) => setTimeout(r, 300));
  }
  throw new Error(`email "${subject}" tidak ditemukan`);
}

test("HR mencari talent pool, mengundang melamar, dan menerbitkan pengumuman yang dikirim lewat email", async ({ page }) => {
  test.setTimeout(90_000);
  const stamp = String(Date.now()).slice(-5);
  const applicant = { email: `pool.pelamar.${stamp}@contoh.test`, name: `Pelamar Pool ${stamp}` };
  const fresh = { email: `pool.baru.${stamp}@contoh.test`, name: `Kandidat Pool ${stamp}` };
  const { api: a } = await candidateWithApplication(applicant.email, `32010145081${stamp}`, applicant.name);
  expect((await a.call("PUT", "/me/talent-pool", { optIn: true })).status).toBe(200);
  const b = await verifiedCandidate(fresh.email, `32010145082${stamp}`, fresh.name);
  expect((await b.call("PUT", "/me/talent-pool", { optIn: true })).status).toBe(200);

  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/talent-pool");
  const form = page.getByRole("form", { name: "Cari talent pool" });
  await form.getByLabel("Nama atau kota").fill(`Pool ${stamp}`);
  await form.getByRole("button", { name: "Cari" }).click();
  const rowA = page.getByRole("row").filter({ hasText: applicant.name });
  const rowB = page.getByRole("row").filter({ hasText: fresh.name });
  await expect(rowA).toContainText("Operator Produksi");
  await expect(rowB).toContainText("Belum pernah melamar");
  await expect(page.getByText(applicant.email)).toHaveCount(0);

  await rowB.getByRole("button", { name: `Undang ${fresh.name} melamar` }).click();
  const dlg = page.getByRole("dialog", { name: `Undang ${fresh.name} melamar` });
  const job = dlg.getByLabel(/^Lowongan/);
  await job.selectOption({ label: (await job.locator("option", { hasText: "Operator Forklift Gudang" }).first().textContent())! });
  await dlg.getByRole("button", { name: "Kirim undangan" }).click();
  await expect(dlg).toBeHidden();
  await expect(rowB).toContainText("Sudah diundang ke 1 lowongan");
  const invite = await mailWith(fresh.email, "Undangan melamar: Operator Forklift Gudang");
  expect(invite).toContain("/lowongan/operator-forklift-karawang");

  // Pengumuman lowongan Operator Produksi dengan kirim email: pelamar aktif menerimanya.
  const title = `Info Psikotes ${stamp}`;
  await page.goto("/staf/pengumuman");
  await page.getByRole("button", { name: "Buat pengumuman" }).click();
  const make = page.getByRole("dialog", { name: "Buat pengumuman" });
  await make.getByLabel(/^Judul/).fill(title);
  await make.getByLabel(/^Isi/).fill(`Psikotes dimulai pukul 08.00, bawa KTP asli (${stamp}).`);
  await make.getByLabel(/^Sasaran/).selectOption("job");
  await make.getByLabel(/^Lowongan/).selectOption({ label: "Operator Produksi" });
  await make.getByRole("button", { name: "Simpan" }).click();
  await expect(make).toBeHidden();
  const row = page.getByRole("listitem").filter({ hasText: title });
  await row.getByRole("button", { name: `Terbitkan ${title}` }).click();
  const pub = page.getByRole("dialog", { name: `Terbitkan ${title}` });
  await pub.getByRole("checkbox").check();
  await pub.getByRole("button", { name: "Terbitkan" }).click();
  await expect(page.getByText(/Pengumuman diterbitkan dan diantre ke \d+ pelamar/)).toBeVisible();
  await expect(row).toContainText(/Dikirim lewat email ke \d+ pelamar aktif/);
  const mail = await mailWith(applicant.email, `Pengumuman PT Arunika Daya Persada: ${title}`);
  expect(mail).toContain(`bawa KTP asli (${stamp})`);
});
