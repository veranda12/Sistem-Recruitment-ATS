import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-4 (BRD 3.1): PTK bernomor dengan PKWT, JD dan kualifikasi; approval dua level (HR lalu Manajemen);
// amandemen penambahan kebutuhan; lowongan dari PTK mewarisi JD; perubahan JD lowongan tayang berversi dan
// memberi tahu pelamar aktif.

test.describe.serial("PTK lanjutan", () => {
  const stamp = String(Date.now()).slice(-6);
  const judul = `Teknisi Listrik ${stamp}`;
  const jd = `Memelihara panel listrik pabrik dan menangani gangguan shift ${stamp}.`;
  let reqId = "";
  let nomor = "";

  test("HM mengajukan PTK PKWT 12 orang; HR memutus level 1 dari rincian", async ({ page }) => {
    const hm = await Api.login("hm.ops@arunika.example");
    const r = await hm.call("POST", "/requisitions", {
      unitCode: "OPS", locationCode: "KRW", title: judul, headcount: 12, employmentType: "contract", contractMonths: 12, track: "STAFF",
      reasonCategory: "penambahan", jobDescription: jd, qualifications: "Minimal SMK Listrik, memiliki sertifikat K3 listrik.",
    });
    expect(r.status).toBe(201);
    reqId = r.body.id;
    nomor = r.body.number;
    expect(nomor).toMatch(/^PTK\/\d{4}\/\d{4,}$/);
    expect((await hm.call("POST", `/requisitions/${reqId}/submit`, { version: 1 })).status).toBe(200);

    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/permintaan");
    const baris = page.getByRole("listitem").filter({ hasText: judul });
    await expect(baris).toContainText(nomor);
    await expect(baris).toContainText("Menunggu persetujuan level 1 dari 2 (HR)");
    await expect(baris).toContainText("PKWT (kontrak) 12 bulan");
    await baris.getByRole("button", { name: `Rincian ${nomor}` }).click();
    const dlg = page.getByRole("dialog");
    await expect(dlg.getByRole("region", { name: "Job description" })).toContainText(jd);
    await dlg.getByLabel("Catatan keputusan PTK").fill("Sesuai MPP 2027");
    await dlg.getByRole("button", { name: "Setujui level 1" }).click();
    await expect(page.getByText("Keputusan PTK disimpan.")).toBeVisible();
    await expect(dlg.getByRole("region", { name: "Keputusan PTK" })).toHaveCount(0);
    await expect(dlg.getByRole("region", { name: "Jejak persetujuan" })).toContainText("Level 1 (HR) menyetujui");
    await dlg.getByRole("button", { name: "Tutup" }).click();
    await expect(baris).toContainText("Menunggu persetujuan level 2 dari 2 (Manajemen)");
    await logout(page);
  });

  test("Manajemen (Super Admin) menyetujui level 2 dari antrean Persetujuan", async ({ page }) => {
    await login(page, "admin@arunika.example");
    await page.goto("/staf/persetujuan");
    const item = page.getByRole("listitem").filter({ hasText: `${nomor} ${judul}` });
    await expect(item).toContainText("Persetujuan PTK level 2 dari 2 (Manajemen)");
    await item.getByRole("button", { name: "Setujui" }).click();
    await expect(page.getByText("PTK disetujui.")).toBeVisible();
    await page.goto("/staf/permintaan");
    await expect(page.getByRole("listitem").filter({ hasText: judul })).toContainText("Disetujui");
    await logout(page);
  });

  test("HM mengajukan tambahan kebutuhan; HR menyetujui; kebutuhan naik", async ({ page }) => {
    await login(page, "hm.ops@arunika.example");
    await page.goto("/staf/permintaan");
    await page.getByRole("listitem").filter({ hasText: judul }).getByRole("button", { name: `Rincian ${nomor}` }).click();
    const dlg = page.getByRole("dialog");
    await dlg.getByRole("button", { name: "Ajukan tambahan kebutuhan" }).click();
    await dlg.getByLabel("Kebutuhan baru (orang)").fill("13");
    await dlg.getByLabel("Alasan tambahan").fill("Tambahan satu teknisi untuk lini baru bulan depan.");
    await dlg.getByRole("button", { name: "Kirim amandemen" }).click();
    await expect(page.getByText("Amandemen diajukan untuk persetujuan.")).toBeVisible();
    await expect(dlg.getByRole("region", { name: "Amandemen" })).toContainText("12 menjadi 13 orang");
    await expect(dlg.getByRole("button", { name: "Ajukan tambahan kebutuhan" })).toHaveCount(0);
    await dlg.getByRole("button", { name: "Tutup" }).click();
    await logout(page);

    // 13 >= ambang 10: dua level. HR level 1 dari rincian, Manajemen level 2 lewat API.
    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/permintaan");
    await page.getByRole("listitem").filter({ hasText: judul }).getByRole("button", { name: `Rincian ${nomor}` }).click();
    const d2 = page.getByRole("dialog");
    await d2.getByRole("button", { name: "Setujui amandemen" }).click();
    await expect(page.getByText("Keputusan amandemen disimpan.")).toBeVisible();
    await expect(d2.getByRole("region", { name: "Amandemen" })).toContainText("Menunggu persetujuan level 2 dari 2 (Manajemen)");
    await d2.getByRole("button", { name: "Tutup" }).click();
    await logout(page);
    const admin = await Api.login("admin@arunika.example");
    const det = await admin.call("GET", `/requisitions/${reqId}`);
    const am = det.body.amendments[0];
    expect((await admin.call("POST", `/requisition-amendments/${am.id}/approve`, { version: am.version, note: "Disetujui" })).status).toBe(200);
    expect((await admin.call("GET", `/requisitions/${reqId}`)).body.requisition.headcount).toBe(13);
  });

  test("lowongan dari PTK mewarisi JD; perubahan JD setelah tayang berversi dan sampai ke pelamar", async ({ page }) => {
    const slug = `teknisi-listrik-${stamp}`;
    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/lowongan");
    await page.getByRole("button", { name: "Buat lowongan" }).click();
    const form = page.getByRole("dialog");
    await form.getByLabel("Judul").fill(`Lowongan ${judul}`);
    await form.getByLabel("Slug URL").fill(slug);
    await form.getByLabel("Unit").selectOption({ label: "Operasional Pabrik" });
    await form.getByLabel("Lokasi").selectOption({ label: "Pabrik Karawang" });
    await form.getByLabel("Permintaan tenaga kerja").selectOption({ label: `${judul} · 13 orang · Staff` });
    await expect(form.getByLabel("Deskripsi")).toHaveValue(jd);
    await form.getByLabel("Kuota").fill("13");
    await form.getByRole("button", { name: "Simpan draft" }).click();
    await expect(page.getByText("Draft lowongan dibuat.")).toBeVisible();
    await logout(page);

    const hr = await Api.login("hr.ops@arunika.example");
    const jobs = await hr.call("GET", "/staff/jobs");
    const job = jobs.body.items.find((j: { slug: string }) => j.slug === slug);
    expect((await hr.call("POST", `/staff/jobs/${job.id}/publish`, { version: job.version })).status).toBe(200);
    const c = await candidateWithApplication(`ptk.${stamp}@contoh.test`, `320201450799${stamp.slice(-4)}`, `Pelamar PTK ${stamp}`);
    expect((await c.api.call("POST", `/jobs/${slug}/apply`, {})).status).toBe(201);

    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/lowongan");
    await page.getByRole("listitem").filter({ hasText: `Lowongan ${judul}` }).getByRole("button", { name: "JD dan kualifikasi" }).click();
    const dlg = page.getByRole("dialog");
    await expect(dlg.getByText(/Lowongan sudah tayang/)).toBeVisible();
    await dlg.getByLabel("Deskripsi (JD)").fill(`${jd} Termasuk shift malam bergilir.`);
    await dlg.getByRole("button", { name: "Simpan perubahan" }).click();
    await expect(dlg.getByText(/Alasan perubahan 10 sampai 2000 karakter/)).toBeVisible();
    await dlg.getByLabel("Alasan perubahan").fill("Penambahan ketentuan shift malam dari HM.");
    await dlg.getByRole("button", { name: "Simpan perubahan" }).click();
    await expect(page.getByText("Lowongan diperbarui; 1 pelamar aktif diberi tahu.")).toBeVisible();
    await expect(dlg.getByRole("region", { name: "Riwayat perubahan" })).toContainText("Deskripsi (JD) diubah");
    await expect(dlg.getByRole("region", { name: "Riwayat perubahan" })).toContainText("1 pelamar diberi tahu");
    await dlg.getByRole("button", { name: "Tutup" }).click();
    await logout(page);

    await expect
      .poll(async () => (await c.api.call("GET", "/me/notifications")).body.items.map((n: { subject: string }) => n.subject).join("|"), { timeout: 15_000 })
      .toContain(`Perubahan informasi lowongan: Lowongan ${judul}`);
  });
});
