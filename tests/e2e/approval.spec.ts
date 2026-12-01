import { expect, test } from "@playwright/test";
import { Api } from "./api";
import { login, logout } from "./helpers";

// Pekerjaan 2-3 (BRD 4.4, UAT-05): HR OPS cuti dan mendelegasikan persetujuan PTK ke recruiter lewat UI; recruiter melihat
// PTK di antrean "Persetujuan" dengan keterangan atas nama HR OPS lalu menyetujuinya; pencabutan langsung berlaku.
// Delegasi lamaran, SLA, pengingat, dan eskalasi diuji di Go (internal/app/approval_sla_test.go) karena butuh jam disuntik.

test.describe.serial("delegasi dan antrean persetujuan", () => {
  const stamp = String(Date.now()).slice(-5);
  const ptk1 = `PTK Delegasi Uji ${stamp}`;
  const ptk2 = `PTK Delegasi Kedua ${stamp}`;

  test("persiapan: HM mengajukan dua PTK", async () => {
    const hm = await Api.login("hm.ops@arunika.example");
    for (const title of [ptk1, ptk2]) {
      const r = await hm.call("POST", "/requisitions", {
        unitCode: "OPS", locationCode: "KRW", title, headcount: 2, employmentType: "contract",
        justification: "Uji delegasi", track: "OPERATOR", jobDescription: "Mengoperasikan dan merawat peralatan sesuai SOP unit.", qualifications: "Minimal SMA/SMK sederajat.", contractMonths: 12, reasonCategory: "penambahan",
      });
      expect(r.status).toBe(201);
      expect((await hm.call("POST", `/requisitions/${r.body.id}/submit`, { version: 1 })).status).toBe(200);
    }
  });

  test("HR OPS mendelegasikan persetujuan PTK ke recruiter", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Persetujuan" }).click();
    await expect(page.getByRole("listitem").filter({ hasText: ptk1 })).toContainText("Sisa 1 hari");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Delegasi" }).click();
    await page.getByRole("button", { name: "Buat delegasi" }).click();
    const dlg = page.getByRole("dialog");
    // Regresi QA D-01 dan D-05: formulir kosong memberi pesan per kolom; label unit tanpa "(opsional)" ganda.
    await expect(dlg.getByText("(opsional) (opsional)")).toHaveCount(0);
    await dlg.getByLabel("Alasan").fill("");
    await dlg.getByRole("button", { name: "Simpan delegasi" }).click();
    await expect(dlg.getByText("Pilih penerima delegasi.")).toBeVisible();
    await expect(dlg.getByText("Format data tidak valid.")).toHaveCount(0);
    await dlg.getByLabel("Penerima delegasi").selectOption({ label: "Maya Sari" });
    await dlg.getByLabel("Ruang lingkup").selectOption({ label: "Persetujuan PTK" });
    await dlg.getByLabel("Alasan").fill("Cuti tahunan pekan ini");
    await dlg.getByRole("button", { name: "Simpan delegasi" }).click();
    await expect(page.getByText("Delegasi dibuat dan tercatat di audit.")).toBeVisible();
    const row = page.getByRole("listitem").filter({ hasText: "Dewi Lestari kepada Maya Sari" }).first();
    await expect(row).toContainText("Aktif");
    await expect(row).toContainText("Persetujuan PTK");
    await logout(page);
  });

  test("recruiter menyetujui PTK atas nama HR OPS dari antrean", async ({ page }) => {
    await login(page, "rekruter.ops@arunika.example");
    await page.getByRole("navigation", { name: "Menu back office" }).getByRole("link", { name: "Persetujuan" }).click();
    const item = page.getByRole("listitem").filter({ hasText: ptk1 });
    await expect(item).toContainText("Dapat Anda putuskan atas nama: Dewi Lestari (delegasi)");
    // Regresi QA D-06: tombol keputusan di antrean memakai ukuran bawaan (bukan kecil 34 px).
    const box = await item.getByRole("button", { name: "Setujui" }).boundingBox();
    expect(box?.height ?? 0).toBeGreaterThanOrEqual(40);
    await item.getByLabel(new RegExp(`^Catatan keputusan untuk PTK/\\d{4}/\\d{4,} ${ptk1}$`)).fill("Sesuai anggaran, atas nama HR");
    await item.getByRole("button", { name: "Setujui" }).click();
    await expect(page.getByText("PTK disetujui.")).toBeVisible();
    await expect(page.getByRole("listitem").filter({ hasText: ptk1 })).toHaveCount(0);
    await expect(page.getByRole("listitem").filter({ hasText: ptk2 })).toBeVisible();

    // Layar ponsel 390 px: tanpa geser horizontal.
    await page.setViewportSize({ width: 390, height: 844 });
    for (const path of ["/staf/persetujuan", "/staf/delegasi"]) {
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
    }
    await page.setViewportSize({ width: 1440, height: 900 });
    await logout(page);
  });

  test("pencabutan oleh HR OPS langsung menghapus kewenangan recruiter", async ({ page }) => {
    await login(page, "hr.ops@arunika.example");
    await page.goto("/staf/delegasi");
    const row = page.getByRole("listitem").filter({ hasText: "Dewi Lestari kepada Maya Sari" }).filter({ hasText: "Aktif" }).first();
    await row.getByRole("button", { name: "Cabut delegasi" }).click();
    await page.getByRole("dialog").getByLabel("Alasan pencabutan").fill("Cuti dibatalkan");
    await page.getByRole("dialog").getByRole("button", { name: "Cabut" }).click();
    await expect(page.getByText("Delegasi dicabut.")).toBeVisible();
    await logout(page);

    const rec = await Api.login("rekruter.ops@arunika.example");
    const q = await rec.call("GET", "/approvals/queue");
    expect(q.status).toBe(200);
    expect(q.body.items.map((i: { title: string }) => i.title)).not.toContain(ptk2);
  });
});
