import { expect, test } from "@playwright/test";
import { Api, verifiedCandidate } from "./api";
import { login } from "./helpers";

// Paket 5: laporan MPP Fulfillment per PTK. Seed tidak punya PTK, jadi data dibuat lewat API di sini:
// PTK MT headcount 2 disetujui hari ini, satu lowongan MT berkuota 2 dari PTK itu, satu kandidat S1 melamar.
// Angka yang diharapkan: headcount 2, kuota 2, lamaran 1, kandidat unik 1, aktif 1, diterima 0, gap 2, terpenuhi 0,00%.

test("staf membuka laporan MPP, memfilter track MT, angka sesuai, ekspor dapat diunduh", async ({ page }) => {
  test.setTimeout(90_000);
  const stamp = String(Date.now()).slice(-5);
  const title = `PTK MT Uji ${stamp}`;

  const hm = await Api.login("hm.ops@arunika.example");
  const hr = await Api.login("hr.ops@arunika.example");
  const req = await hm.call("POST", "/requisitions", {
    unitCode: "OPS", locationCode: "KRW", title, headcount: 2, employmentType: "full_time",
    justification: "Uji laporan MPP", track: "MT_S1_D4", jobDescription: "Mengoperasikan dan merawat peralatan sesuai SOP unit.", qualifications: "Minimal SMA/SMK sederajat.", contractMonths: 12, reasonCategory: "penambahan",
  });
  expect(req.status).toBe(201);
  expect((await hm.call("POST", `/requisitions/${req.body.id}/submit`, { version: 1 })).status).toBe(200);
  expect((await hr.call("POST", `/requisitions/${req.body.id}/approve`, { version: 2, note: "Sesuai anggaran" })).status).toBe(200);
  const slug = `mt-mpp-${stamp}`;
  const job = await hr.call("POST", "/staff/jobs", {
    unitCode: "OPS", locationCode: "KRW", workflowKey: "track-mt-s1-d4", title: `MT Produksi ${stamp}`, slug,
    employmentType: "full_time", quota: 2, requisitionId: req.body.id, minEducation: "S1_D4",
  });
  expect(job.status).toBe(201);
  expect((await hr.call("POST", `/staff/jobs/${job.body.id}/publish`, { version: 1 })).status).toBe(200);

  const cand = await verifiedCandidate(`mpp.${stamp}@contoh.test`, `32010145075${stamp}`, `Kandidat MPP ${stamp}`);
  const prof = await cand.call("GET", "/me/profile");
  expect((await cand.call("PUT", "/me/profile", {
    fullName: `Kandidat MPP ${stamp}`, phone: "081234567890", birthDate: "1999-04-12", city: "Karawang", address: "", summary: "",
    education: [{ level: "S1", institution: "Universitas Contoh", major: "Teknik Industri", startYear: 2017, endYear: 2021, gpa: 3.4 }],
    experiences: [], certifications: [], version: prof.body.version,
  })).status).toBe(200);
  expect((await cand.call("POST", `/jobs/${slug}/apply`, {})).status).toBe(201);

  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/laporan");
  const mpp = page.getByRole("region", { name: "MPP Fulfillment per PTK" });
  await mpp.getByLabel("Track").selectOption("MT_S1_D4");
  await expect(page).toHaveURL(/track=MT_S1_D4/);
  const row = mpp.getByRole("row").filter({ hasText: title });
  await expect(row.getByRole("cell")).toHaveText(["Management Trainee S1/D4", "Operasional Pabrik", /^\d{4}-\d{2}-\d{2}$/, "2", "2", "1", "1", "1", "0", "2", "0,00%", "Belum penuh"]);
  // Filter MT: setiap baris PTK yang tampil ber-track MT.
  for (const r of await mpp.locator("tbody tr").all()) {
    await expect(r.getByRole("cell").first()).toHaveText("Management Trainee S1/D4");
  }

  // Ekspor: masuk antrean, diproses worker, dapat diunduh.
  await mpp.getByRole("button", { name: "Ekspor MPP (CSV)" }).click();
  const item = page.getByRole("listitem").filter({ hasText: "MPP per PTK" }).first();
  await expect
    .poll(async () => {
      await page.getByRole("button", { name: "Muat ulang daftar" }).click();
      return (await item.textContent()) ?? "";
    }, { timeout: 20_000 })
    .toContain("Siap diunduh");
  const [download] = await Promise.all([page.waitForEvent("download"), item.getByRole("button", { name: "Unduh" }).click()]);
  expect(download.suggestedFilename()).toMatch(/^laporan-mpp-\d{8}\.csv$/);
});
