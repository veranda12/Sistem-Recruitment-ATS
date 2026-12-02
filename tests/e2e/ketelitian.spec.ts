import { expect, test, type Page } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-3a: tes Ketelitian & Kecepatan. 20 pasangan (2 halaman), 60 detik, ambang 50.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;

async function ketelitianInvite(stamp: string, email: string, nik: string) {
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `Ketelitian ${stamp}`, category: "Psikotes" });
  expect(bank.status).toBe(201);
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/ketelitian`, { stem: "Tandai SAMA atau BEDA.", pairs: 20, seconds: 60 });
  expect(qv.status).toBe(201);
  const key = `ketelitian-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${key}/versions`, { name: `Ketelitian ${stamp}`, questionVersionIds: [qv.body.id], durationMinutes: 5, passScore: 50 })).status).toBe(201);
  const { applicationId } = await candidateWithApplication(email, nik, `Peserta Teliti ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Ketelitian ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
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

test("peserta di ponsel mengerjakan Ketelitian, staf melihat skor dan ketelitian", async ({ browser, page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);
  const email = `teliti.${stamp}@contoh.test`;
  const { scheduleId } = await ketelitianInvite(stamp, email, `3201014508${stamp}`);

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByRole("heading", { name: "Tes Ketelitian & Kecepatan" })).toBeVisible();
  await expect(p.getByText("Ada 20 pasangan dalam 2 halaman")).toBeVisible();

  // Latihan: tidak dinilai; hasil ditampilkan setelah diperiksa.
  await p.getByRole("button", { name: "Coba latihan" }).click();
  await expect(p.getByRole("heading", { name: "Latihan", exact: true })).toBeVisible();
  await answerPage(p);
  await p.getByRole("button", { name: "Periksa latihan" }).click();
  await expect(p.getByText("Benar 5 dari 5.")).toBeVisible();
  await p.getByRole("button", { name: "Mulai tes sekarang" }).click();

  await expect(p.getByRole("heading", { name: "Halaman 1 dari 2" })).toBeVisible();
  expect(await answerPage(p)).toBe(10);
  // Memilih tanda yang sama lagi membatalkan; dipilih ulang.
  const r1 = p.getByRole("list", { name: "Pasangan" }).getByRole("listitem").first();
  const pressed = r1.getByRole("button", { pressed: true });
  const label = (await pressed.textContent()) ?? "";
  await pressed.tap();
  await expect(r1.getByRole("button", { pressed: true })).toHaveCount(0);
  await r1.getByRole("button", { name: label }).tap();
  await expect(p.getByText("Dijawab 10 dari 20")).toBeVisible();
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

  await p.getByRole("button", { name: "Berikutnya" }).tap();
  await expect(p.getByRole("heading", { name: "Halaman 2 dari 2" })).toBeVisible();
  // Halaman 2: 9 benar, 1 salah. Skor = (19 - 1) / 20 x 100 = 90.
  await answerPage(p, 3);
  await p.getByRole("button", { name: "Selesai" }).tap();
  await expect(p.getByRole("heading", { name: "Bukti penerimaan jawaban" })).toBeVisible({ timeout: 30_000 });
  await phone.close();

  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/ujian/${scheduleId}`);
  const prow = page.getByRole("row").filter({ hasText: `Peserta Teliti ${stamp}` });
  await expect(prow).toContainText("90");
  await prow.getByRole("link", { name: "Hasil Ketelitian" }).click();
  await expect(page.getByRole("heading", { name: /Hasil Ketelitian P-/ })).toBeVisible();
  await expect(page.getByText(`Peserta Teliti ${stamp}`)).toHaveCount(0);
  await expect(page.getByText("memenuhi ambang")).toBeVisible();
  await expect(page.getByText("95%", { exact: true })).toBeVisible();
  await expect(page.getByText("20/20", { exact: true })).toBeVisible();
});
