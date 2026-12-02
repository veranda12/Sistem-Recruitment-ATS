import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-7: laporan hasil tes (rekap, pareto) dan ekspor metrik psikotes. Dua peserta Ketelitian: satu benar semua, satu salah semua.

const day = 24 * 60 * 60 * 1000;

type Pair = { left: string; right: string };
type Item = { itemId: string; ketelitian: { pairs: Pair[] } };

/** Peserta menyelesaikan tes lewat API: tanda SAMA bila teks kiri = kanan (dibalik bila wrong), lalu kirim. */
async function finish(api: Api, wrong: boolean) {
  const inv = await api.call("GET", "/me/exam-invitations");
  const id = inv.body.items.at(-1).id as string;
  const st = await api.call("POST", `/exam-invitations/${id}/start`, {});
  expect(st.status).toBe(201);
  const answers = (st.body.items as Item[]).map((it) => {
    const marks = it.ketelitian.pairs.map((p) => ((p.left === p.right) !== wrong ? "S" : "B")).join("");
    return { itemId: it.itemId, baseRevision: 0, value: { marks } };
  });
  const saved = await api.call("PUT", `/exam-attempts/${st.body.id}/answers`, { opId: `lap-e2e-${wrong ? "b" : "a"}-${Date.now()}`, answers });
  expect(saved.status).toBe(200);
  const rev = (await api.call("GET", `/exam-attempts/${st.body.id}`)).body.revision as number;
  const sub = await api.call("POST", `/exam-attempts/${st.body.id}/submit`, { expectedRevision: rev }, { "Idempotency-Key": `lap-e2e-submit-${wrong ? "b" : "a"}-${Date.now()}` });
  expect(sub.status).toBe(200);
}

test("HR melihat rekap hasil tes, pareto paket tidak lulus, dan mengekspor metrik psikotes", async ({ page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `Lap ${stamp}`, category: "Psikotes" });
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/ketelitian`, { stem: "Tandai SAMA atau BEDA.", pairs: 20, seconds: 60 });
  expect(qv.status).toBe(201);
  const key = `lap-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${key}/versions`, { name: `Paket Lap ${stamp}`, questionVersionIds: [qv.body.id], durationMinutes: 5, passScore: 50 })).status).toBe(201);
  const hr = await Api.login("hr.ops@arunika.example");
  const rec = await Api.login("rekruter.ops@arunika.example");
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Jadwal Lap ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
  expect(sch.status).toBe(201);

  const people = [];
  for (const [i, wrong] of [false, true].entries()) {
    const { api, applicationId } = await candidateWithApplication(`lap${i}.${stamp}@contoh.test`, `3201014511${stamp}`.slice(0, 15) + String(i), `Peserta Lap ${i} ${stamp}`);
    const det = await rec.call("GET", `/applications/${applicationId}`);
    expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
    expect((await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] })).body.results[0].outcome).toBe("invited");
    people.push({ api, wrong });
  }
  for (const p of people) await finish(p.api, p.wrong);

  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/laporan");
  const hasil = page.getByRole("region", { name: "Hasil tes" });
  const row = hasil.getByRole("row").filter({ hasText: `Jadwal Lap ${stamp}` });
  await expect(row).toBeVisible();
  const cells = (await row.getByRole("cell").allTextContents()).map((c) => c.trim());
  // Track, peserta, lulus, tidak lulus, tanpa keputusan, % lulus, rata-rata skor.
  expect(cells.slice(1, 7)).toEqual(["2", "1", "1", "0", "50,00%", "50"]);
  await expect(hasil.getByRole("table", { name: "Paket tidak lulus (di bawah ambang paket)" }).getByRole("row", { name: new RegExp(`Paket Lap ${stamp}`) })).toBeVisible();

  await hasil.getByRole("button", { name: "Ekspor metrik psikotes (CSV)" }).click();
  await expect(page.getByText("Ekspor masuk antrean")).toBeVisible();
  // Worker memproses beberapa saat setelah permintaan: muat ulang daftar sampai siap.
  await expect(async () => {
    await page.getByRole("button", { name: "Muat ulang daftar" }).click();
    await expect(page.getByText(/Metrik psikotes · .* · Siap diunduh · \d+ baris/).first()).toBeVisible({ timeout: 1_500 });
  }).toPass({ timeout: 30_000 });
});
