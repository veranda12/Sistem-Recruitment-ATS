import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-4: HR menerbitkan battery (Kraepelin + Ketelitian) lewat UI, memberi nilai tinjauan Kraepelin,
// lalu hasil battery terhitung. Workflow bersama tidak diubah di E2E (spec lain bergantung padanya); pemindahan tahap
// oleh battery diuji di TestBatteryEndToEnd.

const day = 24 * 60 * 60 * 1000;

test("HR menerbitkan battery, memberi nilai tinjauan, dan melihat hasil battery", async ({ page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);
  const ex = await Api.login("penguji@arunika.example");
  const hr = await Api.login("hr.ops@arunika.example");
  const bank = (await ex.call("POST", "/exam-banks", { name: `Battery ${stamp}`, category: "Psikotes" })).body.id;
  const kr = (await ex.call("POST", `/exam-banks/${bank}/kraepelin`, { stem: "Kraepelin", columns: 5, rows: 10, secondsPerColumn: 10 })).body.id;
  const kt = (await ex.call("POST", `/exam-banks/${bank}/ketelitian`, { stem: "Ketelitian", pairs: 20, seconds: 60 })).body.id;
  const krKey = `kr-${stamp}`;
  const ktKey = `kt-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${krKey}/versions`, { name: `Kraepelin ${stamp}`, questionVersionIds: [kr], durationMinutes: 10, passScore: 0 })).status).toBe(201);
  expect((await ex.call("POST", `/exam-packages/${ktKey}/versions`, { name: `Ketelitian ${stamp}`, questionVersionIds: [kt], durationMinutes: 5, passScore: 0 })).status).toBe(201);

  const name = `Peserta Battery ${stamp}`;
  const { api: cand, applicationId } = await candidateWithApplication(`battery.${stamp}@contoh.test`, `3201014511${stamp}`, name);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const schedules: Record<string, string> = {};
  for (const key of [krKey, ktKey]) {
    // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
    const s = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Jadwal ${key}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
    schedules[key] = s.body.id;
    expect((await hr.call("POST", `/exam-schedules/${s.body.id}/invitations`, { applicationIds: [applicationId] })).body.results[0].outcome).toBe("invited");
  }

  // HR menerbitkan battery lewat UI sebelum nilai dirilis.
  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/battery");
  await page.getByLabel(/Kunci battery/).fill(`battery-${stamp}`);
  await page.getByLabel(/Nama battery/).fill(`Battery Operator ${stamp}`);
  await page.getByLabel("Paket subtes 1").selectOption(krKey);
  await page.getByLabel("Cut-off 1").fill("60");
  await page.getByRole("button", { name: "Tambah subtes" }).click();
  await page.getByLabel("Paket subtes 2").selectOption(ktKey);
  await page.getByLabel("Cut-off 2").fill("50");
  await page.getByLabel(/Ambang lulus battery/).fill("60");
  await page.getByRole("button", { name: "Terbitkan versi battery" }).click();
  await expect(page.getByText(`Battery battery-${stamp} versi 1 diterbitkan.`)).toBeVisible();
  await expect(page.getByRole("list", { name: "Daftar battery" })).toContainText(`${krKey}: bobot 1, cut-off 60`);

  // Peserta mengerjakan kedua subtes (lewat API), HR merilis.
  const invs = (await cand.call("GET", "/me/exam-invitations")).body.items as { id: string; scheduleId?: string; packageName?: string }[];
  for (const inv of invs) {
    const st = await cand.call("POST", `/exam-invitations/${inv.id}/start`, {});
    expect(st.status).toBe(201);
    const items = st.body.items as { itemId: string; kraepelin?: { digits: string }; ketelitian?: { pairs: { left: string; right: string }[] } }[];
    type Ans = { itemId: string; baseRevision: number; value: { marks?: string; digits?: string } };
    const answers = items.flatMap((it): Ans[] => {
      if (it.ketelitian) return [{ itemId: it.itemId, baseRevision: 0, value: { marks: it.ketelitian.pairs.map((p) => (p.left === p.right ? "S" : "B")).join("") } }];
      if (it.kraepelin && it === items[0]) {
        const d = it.kraepelin.digits;
        let s = "";
        for (let i = 0; i + 1 < d.length; i++) s += String((Number(d[i]) + Number(d[i + 1])) % 10);
        return [{ itemId: it.itemId, baseRevision: 0, value: { digits: s } }];
      }
      return [];
    });
    const ack = await cand.call("PUT", `/exam-attempts/${st.body.id}/answers`, { opId: `bt-${stamp}-${inv.id.slice(0, 8)}`, answers });
    expect(ack.status).toBe(200);
    expect((await cand.call("POST", `/exam-attempts/${st.body.id}/submit`, { expectedRevision: ack.body.revision }, { "Idempotency-Key": `bt-submit-${inv.id}` })).status).toBe(200);
  }
  for (const sid of Object.values(schedules)) expect((await hr.call("POST", `/exam-schedules/${sid}/release`)).status).toBe(200);

  // Battery menunggu nilai tinjauan Kraepelin.
  await page.getByRole("listitem").filter({ hasText: `Battery Operator ${stamp}` }).getByRole("button", { name: "Hasil" }).click();
  await expect(page.getByText("Belum ada hasil battery dalam akses Anda.")).toBeVisible();

  await page.goto(`/staf/ujian/${schedules[krKey]}`);
  await page.getByRole("row").filter({ hasText: name }).getByRole("link", { name: "Hasil Kraepelin" }).click();
  await expect(page.getByRole("heading", { name: "Nilai tinjauan" })).toBeVisible();
  await expect(page.getByText("Belum dinilai.")).toBeVisible();
  await page.getByLabel("Baik (80)").check();
  await page.getByRole("button", { name: "Simpan nilai tinjauan" }).click();
  await expect(page.getByText("Saat ini: Baik (80).")).toBeVisible();

  // (80 + 100) / 2 = 90, lulus.
  await page.goto("/staf/battery");
  await page.getByRole("listitem").filter({ hasText: `Battery Operator ${stamp}` }).getByRole("button", { name: "Hasil" }).click();
  const row = page.getByRole("row").filter({ hasText: name });
  await expect(row).toContainText("90");
  await expect(row).toContainText("Lulus");
  await expect(row).toContainText(`${krKey}: 80 (tinjauan)`);
  await expect(row).toContainText(`${ktKey}: 100`);
});
