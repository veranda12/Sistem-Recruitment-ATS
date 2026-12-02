import { expect, test } from "@playwright/test";
import { candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-8 (BRD K-01): editor syarat memakai field data kandidat berlabel Indonesia, simulasi menjelaskan syarat yang
// gagal, dan dialog pindah tahap menampilkan rincian guard_failed. Draft tidak disimpan agar workflow standar tetap utuh;
// aturan di server diuji di TestRuleEngineCandidateFacts.

test("editor syarat memakai data kandidat dan simulasi menjelaskan syarat yang belum terpenuhi", async ({ page }) => {
  await login(page, "admin@arunika.example");
  await page.goto("/staf/workflow");
  await page.getByRole("link", { name: "Rekrutmen Standar" }).click();
  await expect(page.getByRole("heading", { name: "Simulasi lamaran" })).toBeVisible();

  // Transisi manual "Lolos screening": field ujian dan hasil persetujuan tidak ditawarkan.
  const edges = page.locator("section").filter({ has: page.getByRole("heading", { name: "Transisi dan aturan" }) });
  const edge = edges.getByRole("listitem").first();
  await expect(edge.getByRole("textbox", { name: /^Label/ })).toHaveValue("Lolos screening");
  await edge.getByRole("button", { name: "Tambah syarat" }).click();
  const field = edge.getByLabel("Field syarat 1");
  const options = await field.locator("option").allTextContents();
  expect(options).toContain("Usia (tahun)");
  expect(options).toContain("Jenjang pendidikan tertinggi");
  expect(options).not.toContain("Nilai ujian");
  expect(options).not.toContain("Hasil persetujuan");

  await field.selectOption({ label: "Usia (tahun)" });
  await edge.getByLabel("Operator syarat 1").selectOption({ label: "maksimal" });
  await edge.getByLabel("Nilai syarat 1").fill("30");
  await edge.getByRole("button", { name: "Tambah syarat" }).click();
  await edge.getByLabel("Field syarat 2").selectOption({ label: "Jenjang pendidikan tertinggi" });
  await expect(edge.getByLabel("Operator syarat 2")).toHaveValue("eq");
  await edge.getByLabel("Operator syarat 2").selectOption({ label: "minimal" });
  await edge.getByLabel("Nilai syarat 2").selectOption({ label: "D3" });
  await expect(page.getByText(/ada perubahan belum disimpan/)).toBeVisible();

  const sim = page.locator("section").filter({ has: page.getByRole("heading", { name: "Simulasi lamaran" }) });
  await sim.getByLabel("Usia (tahun)").fill("35");
  await sim.getByLabel("Jenjang pendidikan tertinggi").selectOption({ label: "S1/D4" });
  await sim.getByRole("button", { name: "Jalankan simulasi" }).click();
  await expect(sim).toContainText("Berhenti di Screening");
  await expect(sim).toContainText("Usia (tahun) maksimal 30");
  await expect(sim).not.toContainText("Jenjang pendidikan tertinggi minimal D3");

  await sim.getByLabel("Usia (tahun)").fill("28");
  await sim.getByRole("button", { name: "Jalankan simulasi" }).click();
  await expect(sim).toContainText("Berakhir di Interview");
  await expect(sim).not.toContainText("Syarat belum terpenuhi");
  await logout(page);
});

test("dialog pindah tahap menampilkan syarat yang belum terpenuhi", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const { applicationId } = await candidateWithApplication(`rule.${stamp}@contoh.test`, `32010145078${stamp}`, `Kandidat Rule ${stamp}`);
  await login(page, "hr.ops@arunika.example");
  // Jawaban server ditiru agar workflow standar tidak perlu diubah; bentuknya sama dengan galat guard_failed nyata.
  await page.route(`**/api/v1/applications/${applicationId}/transitions`, (route) =>
    route.fulfill({
      status: 409,
      contentType: "application/json",
      body: JSON.stringify({
        error: {
          code: "guard_failed",
          message: "Syarat perpindahan tahap belum terpenuhi.",
          requestId: "uji",
          details: {
            unmet: [
              { field: "candidate.age", label: "Usia (tahun)", op: "lte", value: 30 },
              { field: "candidate.city", label: "Domisili (kota)", op: "in", value: ["Karawang", "Kota Bekasi"] },
            ],
          },
        },
      }),
    }),
  );
  await page.goto(`/staf/lamaran/${applicationId}`);
  await page.getByRole("button", { name: /Lolos screening: ke Ujian/ }).click();
  const dlg = page.getByRole("dialog");
  await dlg.getByRole("button", { name: "Konfirmasi" }).click();
  const alert = dlg.getByRole("alert");
  await expect(alert).toContainText("Syarat perpindahan tahap belum terpenuhi.");
  await expect(alert).toContainText("Syarat yang belum terpenuhi menurut data saat melamar:");
  await expect(alert).toContainText("Usia (tahun) maksimal 30");
  await expect(alert).toContainText("Domisili (kota) salah satu dari Karawang, Kota Bekasi");
  await dlg.getByRole("button", { name: "Batal" }).click();
  await page.unroute(`**/api/v1/applications/${applicationId}/transitions`);
  await logout(page);
});
