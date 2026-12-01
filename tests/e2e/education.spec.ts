import { expect, test } from "@playwright/test";
import { login } from "./helpers";
import { Api, candidateWithApplication, verifiedCandidate } from "./api";

// Paket 2 BRD: syarat pendidikan lowongan (kandidat yang tidak memenuhi melihat alasannya dan tidak dapat mengirim)
// dan kategori histori Hijau/Kuning di detail lamaran staf (hanya informasi, bukan penolakan otomatis).

test("kandidat D3 di lowongan MT (minimal S1/D4): syarat terlihat, alasan tampil, lamaran tidak dapat dikirim", async ({ page }) => {
  const email = `pendidikan.d3.${Date.now()}@contoh.test`;
  const c = await verifiedCandidate(email, "3201014507998901", "Rani Diploma");
  const p = await c.call("GET", "/me/profile");
  const put = await c.call("PUT", "/me/profile", {
    fullName: "Rani Diploma", phone: "081234567890", birthDate: "1999-04-12", city: "Jakarta", address: "", summary: "",
    education: [{ level: "D3", institution: "Politeknik Contoh", major: "Akuntansi", startYear: 2017, endYear: 2020, gpa: 3.5 }],
    experiences: [], certifications: [], version: p.body.version,
  });
  expect(put.status).toBe(200);

  await login(page, email);
  await page.goto("/lowongan/management-trainee-teknologi");
  await expect(page.getByRole("heading", { name: "Syarat pendidikan" })).toBeVisible();
  await expect(page.getByText(/Minimal S1\/D4\. D4 setara S1\./)).toBeVisible();
  await page.getByRole("button", { name: "Lamar posisi ini" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("button", { name: "Kirim lamaran" }).click();
  await expect(dialog.getByText("Syarat pendidikan belum terpenuhi")).toBeVisible();
  await expect(dialog.getByText(/pendidikan tertinggi di profil Anda D3/)).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Kirim lamaran" })).toHaveCount(0);
  await expect(dialog.getByRole("link", { name: "Perbarui riwayat pendidikan" })).toBeVisible();
});

test("staf melihat kategori Kuning beserta alasannya pada lamaran ulang di track yang sama", async ({ page }) => {
  const email = `histori.kuning.${Date.now()}@contoh.test`;
  const { api: cand, applicationId: lama } = await candidateWithApplication(email, "3201014507998902", "Bayu Histori");
  const hr = await Api.login("hr.ops@arunika.example");
  const det = await hr.call("GET", `/applications/${lama}`);
  expect((await hr.call("POST", `/applications/${lama}/transitions`, { kind: "reject", reason: "Belum memenuhi hasil tes", expectedVersion: det.body.version })).status).toBe(200);
  const baru = await cand.call("POST", "/jobs/operator-forklift-karawang/apply", {});
  expect(baru.status).toBe(201);

  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/lamaran/${baru.body.applicationId}`);
  await expect(page.getByRole("heading", { name: /Kategori histori/ })).toContainText("Kuning: perlu ditinjau");
  await expect(page.getByText(/Perlu ditinjau manusia; bukan penolakan otomatis\./)).toBeVisible();
  await expect(page.getByText(/Ditolak di track Operator pada/).first()).toBeVisible();
  // Sejak pekerjaan 2-2 (R-H1) lamaran Kuning juga ditahan di Need Review sampai HR memutus.
  await expect(page.getByRole("region", { name: "Need Review" })).toContainText("Menunggu keputusan");
  await expect(page.getByRole("link", { name: "Operator Produksi" }).first()).toBeVisible();
});
