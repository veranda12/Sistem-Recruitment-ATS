import { expect, test } from "@playwright/test";
import { Api, verifiedCandidate } from "./api";
import { login } from "./helpers";

// Regresi: pelamar di lowongan workflow track (tahap "Tes Kompetensi", kunci tes_kompetensi) harus muncul di dialog
// "Undang peserta"; sebelumnya dialog hanya mencari kunci tahap "ujian" sehingga daftar tidak memuat mereka.

const day = 24 * 60 * 60 * 1000;

test("pelamar di tahap Tes Kompetensi (workflow track) muncul di dialog Undang peserta dan dapat diundang", async ({ page }) => {
  test.setTimeout(120_000);
  const kode = Date.now();
  const hm = await Api.login("hm.ops@arunika.example");
  const ptk = await hm.call("POST", "/requisitions", {
    unitCode: "OPS", locationCode: "KRW", title: `Permintaan undang ${kode}`, headcount: 2, employmentType: "contract", track: "STAFF", jobDescription: "Mengoperasikan dan merawat peralatan sesuai SOP unit.", qualifications: "Minimal SMA/SMK sederajat.", contractMonths: 12, reasonCategory: "penambahan",
  });
  expect(ptk.status).toBe(201);
  expect((await hm.call("POST", `/requisitions/${ptk.body.id}/submit`, { version: ptk.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  expect((await hr.call("POST", `/requisitions/${ptk.body.id}/approve`, { version: ptk.body.version + 1, note: "E2E undang peserta" })).status).toBe(200);
  const slug = `undang-staf-${kode}`;
  const job = await hr.call("POST", "/staff/jobs", {
    unitCode: "OPS", locationCode: "KRW", workflowKey: "track-staff", title: `Lowongan undang ${kode}`, slug, employmentType: "contract",
    description: "Uji dialog undang peserta.", requirements: "Uji dialog undang peserta.", quota: 1, requisitionId: ptk.body.id,
  });
  expect(job.status).toBe(201);
  expect((await hr.call("POST", `/staff/jobs/${job.body.id}/publish`, { version: 1 })).status).toBe(200);

  const nama = `Pelamar Undang ${kode}`;
  const cand = await verifiedCandidate(`undang.${kode}@contoh.test`, `3201014512${String(kode).slice(-6)}`, nama);
  const prof = await cand.call("GET", "/me/profile");
  expect((await cand.call("PUT", "/me/profile", {
    fullName: nama, phone: "081234567890", birthDate: "1999-04-12", city: "Karawang", address: "", summary: "",
    education: [{ level: "SMK", institution: "SMK Negeri 1 Karawang", major: "Mesin", startYear: 2014, endYear: 2017, gpa: null }],
    experiences: [], certifications: [], version: prof.body.version,
  })).status).toBe(200);
  const ap = await cand.call("POST", `/jobs/${slug}/apply`, {});
  expect(ap.status).toBe(201);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${ap.body.applicationId}`);
  expect((await rec.call("POST", `/applications/${ap.body.applicationId}/transitions`, { kind: "manual", to: "tes_kompetensi", reason: "Lolos screening", expectedVersion: det.body.version })).status).toBe(200);

  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `Undang ${kode}`, category: "Psikotes" });
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/ketelitian`, { stem: "Tandai SAMA atau BEDA.", pairs: 20, seconds: 60 });
  expect((await ex.call("POST", `/exam-packages/undang-${kode}/versions`, { name: `Paket Undang ${kode}`, questionVersionIds: [qv.body.id], durationMinutes: 5, passScore: 50 })).status).toBe(201);
  const sch = await hr.call("POST", "/exam-schedules", {
    packageKey: `undang-${kode}`, name: `Jadwal Undang ${kode}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString(),
  });
  expect(sch.status).toBe(201);

  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/ujian/${sch.body.id}`);
  await page.getByRole("button", { name: "Undang peserta" }).click();
  const dialog = page.getByRole("dialog");
  const pilihan = dialog.getByLabel(new RegExp(`${nama} · Lowongan undang ${kode}`));
  await expect(pilihan).toBeVisible();
  await pilihan.check();
  await dialog.getByRole("button", { name: /^Undang \d+$/ }).click();
  await expect(page.getByRole("row").filter({ hasText: nama })).toBeVisible();
});
