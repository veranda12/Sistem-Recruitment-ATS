import { createServer, type Server } from "node:http";
import { expect, test, type Page } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-5: interpretasi AI hasil psikotes dengan Ollama palsu (:18090, AI_OLLAMA_URL di playwright.config.ts).

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;

async function ketelitianInvite(stamp: string, email: string, nik: string) {
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `AI ${stamp}`, category: "Psikotes" });
  expect(bank.status).toBe(201);
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/ketelitian`, { stem: "Tandai SAMA atau BEDA.", pairs: 20, seconds: 60 });
  expect(qv.status).toBe(201);
  const key = `ai-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${key}/versions`, { name: `AI ${stamp}`, questionVersionIds: [qv.body.id], durationMinutes: 5, passScore: 50 })).status).toBe(201);
  const { applicationId } = await candidateWithApplication(email, nik, `Peserta AI ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `AI ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
  expect(sch.status).toBe(201);
  expect((await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] })).body.results[0].outcome).toBe("invited");
  return { scheduleId: sch.body.id as string };
}

/** Menjawab semua pasangan di halaman dengan benar (SAMA bila teks kiri = kanan). */
async function answerPage(page: Page, wrongAt = -1) {
  const rows = page.getByRole("list", { name: "Pasangan" }).getByRole("listitem");
  const n = await rows.count();
  for (let i = 0; i < n; i++) {
    const row = rows.nth(i);
    const texts = await row.locator(".font-mono > span").allTextContents();
    let same = texts[0] === texts[2];
    if (i === wrongAt) same = !same;
    await row.getByRole("button", { name: same ? "SAMA" : "BEDA" }).tap();
    await expect(row.getByRole("button", { name: same ? "SAMA" : "BEDA" })).toHaveAttribute("aria-pressed", "true");
  }
  return n;
}


let fake: Server;
let calls = 0;
test.beforeAll(async () => {
  fake = createServer((req, res) => {
    calls++;
    req.resume();
    req.on("end", () => {
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify({ response: ["Ringkasan: kerja stabil.", "Kekuatan: teliti.", "Perhatian: tidak ada.", "Panduan probing wawancara: 1. Ceritakan pengalaman kerja berulang."].join(" ") }));
    });
  });
  await new Promise<void>((ok) => fake.listen(18090, "127.0.0.1", ok));
});
test.afterAll(async () => {
  await new Promise<void>((ok) => fake.close(() => ok()));
});

test("HR meminta interpretasi AI, meninjau narasi, dan skor tidak berubah", async ({ browser, page }) => {
  test.setTimeout(150_000);
  const stamp = String(Date.now()).slice(-6);
  const email = `ai.${stamp}@contoh.test`;
  const { scheduleId } = await ketelitianInvite(stamp, email, `3201014509${stamp}`);

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await p.getByRole("button", { name: "Coba latihan" }).click();
  await answerPage(p);
  await p.getByRole("button", { name: "Periksa latihan" }).click();
  await p.getByRole("button", { name: "Mulai tes sekarang" }).click();
  await expect(p.getByRole("heading", { name: "Halaman 1 dari 2" })).toBeVisible();
  await answerPage(p);
  await p.getByRole("button", { name: "Berikutnya" }).tap();
  await expect(p.getByRole("heading", { name: "Halaman 2 dari 2" })).toBeVisible();
  await answerPage(p);
  await p.getByRole("button", { name: "Selesai" }).tap();
  await expect(p.getByRole("heading", { name: "Bukti penerimaan jawaban" })).toBeVisible({ timeout: 30_000 });
  await phone.close();

  // Saklar bawaan mati: bagian AI tidak tampil.
  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/ujian/${scheduleId}`);
  const prow = page.getByRole("row").filter({ hasText: `Peserta AI ${stamp}` });
  await prow.getByRole("link", { name: "Hasil Ketelitian" }).click();
  await expect(page.getByRole("heading", { name: /Hasil Ketelitian P-/ })).toBeVisible();
  const resultUrl = page.url();
  await expect(page.getByRole("heading", { name: "Interpretasi AI" })).toHaveCount(0);

  const admin = await Api.login("admin@arunika.example");
  const on = await admin.call("PUT", "/admin/settings/ai.enabled.psikotes.OPERATOR", { value: true, expectedVersion: 0, reason: "Uji E2E interpretasi AI" });
  expect(on.status).toBe(200);
  await page.goto(resultUrl);
  await expect(page.getByRole("heading", { name: "Interpretasi AI" })).toBeVisible();
  await expect(page.getByText("bukan keputusan")).toBeVisible();
  const scoreBefore = await page.getByText("memenuhi ambang").count();

  await page.getByRole("button", { name: "Buat interpretasi" }).click();
  await expect(page.getByText("Panduan probing wawancara: 1. Ceritakan pengalaman kerja berulang.")).toBeVisible({ timeout: 30_000 });
  expect(calls).toBe(1);

  await page.getByLabel("Setuju", { exact: true }).check();
  await page.getByLabel("Catatan peninjau (opsional)").fill("Sesuai pengamatan wawancara.");
  await page.getByRole("button", { name: "Simpan catatan" }).click();
  await expect(page.getByRole("list", { name: "Catatan peninjau" })).toContainText("Sesuai pengamatan wawancara.");

  await page.reload();
  await expect(page.getByText("memenuhi ambang")).toHaveCount(scoreBefore);
  await expect(page.getByText("Sesuai pengamatan wawancara.")).toBeVisible();
});
