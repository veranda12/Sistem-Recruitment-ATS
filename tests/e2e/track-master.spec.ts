import { expect, test } from "@playwright/test";
import { login } from "./helpers";
import { Api } from "./api";

// Pekerjaan 2-9: admin menambah track lewat halaman Track rekrutmen, track langsung tersedia di form PTK dan filter
// portal, lalu dinonaktifkan dan hilang dari pilihan data baru. Kode unik per run karena DB E2E dipakai bersama.

test("admin menambah track, track dipakai PTK, lalu dinonaktifkan", async ({ page }) => {
  const kode = `SPV_${Date.now() % 1_000_000}`;
  await login(page, "admin@arunika.example");
  await page.goto("/staf/track");
  await expect(page.getByRole("heading", { name: "Track rekrutmen" })).toBeVisible();
  await expect(page.getByText("Management Trainee S1/D4", { exact: false }).first()).toBeVisible();

  await page.getByRole("button", { name: "Tambah track" }).click();
  const dlg = page.getByRole("dialog");
  await dlg.getByLabel(/^Kode/).fill(kode.toLowerCase());
  await expect(dlg.getByLabel(/^Kode/)).toHaveValue(kode);
  await dlg.getByLabel(/^Nama/).fill(`Supervisor ${kode}`);
  await dlg.getByLabel(/^Label program/).fill("Supervisor Produksi");
  await dlg.getByLabel(/^Pendidikan minimal/).selectOption("D3");
  // Wajib workflow khusus padahal belum ada workflow track ini: ditolak dengan pesan yang jelas.
  await dlg.getByLabel("Lowongan wajib memakai workflow khusus track ini").check();
  await dlg.getByRole("button", { name: "Simpan" }).click();
  await expect(dlg.getByText("Belum ada workflow khusus track ini", { exact: false })).toBeVisible();
  await dlg.getByLabel("Lowongan wajib memakai workflow khusus track ini").uncheck();
  await dlg.getByRole("button", { name: "Simpan" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  const baris = page.locator("li", { hasText: `(${kode})` });
  await expect(baris).toContainText("Aktif");
  await expect(baris).toContainText("pendidikan minimal D3");

  // Track baru langsung ada di daftar publik dan filter portal.
  const api = await Api.login("hm.ops@arunika.example");
  const daftar = await api.call("GET", "/tracks");
  expect(daftar.status).toBe(200);
  expect((daftar.body as { items: { code: string }[] }).items.map((t) => t.code)).toContain(kode);

  // Form PTK HM menawarkan track baru.
  const hm = await page.context().browser()!.newContext();
  const hmPage = await hm.newPage();
  await login(hmPage, "hm.ops@arunika.example");
  await hmPage.goto("/staf/permintaan");
  await hmPage.getByRole("button", { name: "Ajukan permintaan" }).click();
  await expect(hmPage.getByRole("dialog").getByLabel(/^Track/).locator(`option[value="${kode}"]`)).toHaveCount(1);
  await hm.close();

  // Nonaktifkan: tetap terdaftar di admin, hilang dari pilihan data baru.
  await baris.getByRole("button", { name: "Ubah" }).click();
  const ubah = page.getByRole("dialog");
  await ubah.getByLabel(/^Aktif/).uncheck();
  await expect(ubah.getByText("Track akan dinonaktifkan")).toBeVisible();
  await ubah.getByRole("button", { name: "Simpan" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await expect(baris).toContainText("Nonaktif");
  const ptk = await api.call("POST", "/requisitions", {
    unitCode: "OPS", locationCode: "KRW", title: `Permintaan ${kode}`, headcount: 1, employmentType: "contract", track: kode,
    jobDescription: "Mengawasi lini produksi sesuai SOP.", qualifications: "Minimal D3.", contractMonths: 12, reasonCategory: "penambahan",
  });
  expect(ptk.status).toBe(422);
});
