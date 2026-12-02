import { expect, test, type Page } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-6: kartu peserta (QR) dan absensi sesi; jadwal wajib hadir menolak mulai sebelum pengawas mencatat hadir.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;

async function ketelitianInvite(stamp: string, email: string, nik: string) {
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `Hadir ${stamp}`, category: "Psikotes" });
  expect(bank.status).toBe(201);
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/ketelitian`, { stem: "Tandai SAMA atau BEDA.", pairs: 20, seconds: 60 });
  expect(qv.status).toBe(201);
  const key = `hadir-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${key}/versions`, { name: `Hadir ${stamp}`, questionVersionIds: [qv.body.id], durationMinutes: 5, passScore: 50 })).status).toBe(201);
  const { applicationId } = await candidateWithApplication(email, nik, `Peserta Hadir ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Hadir ${stamp}`, attendanceRequired: true, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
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


test("peserta wajib hadir: kartu QR di ponsel, pengawas mencatat kode, lalu ujian dapat dimulai", async ({ browser, page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);
  const email = `hadir.${stamp}@contoh.test`;
  const { scheduleId } = await ketelitianInvite(stamp, email, `3201014510${stamp}`);

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await expect(p.getByText("Wajib dicatat hadir oleh pengawas")).toBeVisible();
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByText("Anda belum dicatat hadir")).toBeVisible();

  await p.getByRole("button", { name: "Tampilkan kartu peserta" }).click();
  const card = p.getByRole("region", { name: "Kartu peserta" });
  await expect(card.getByRole("img", { name: /Kode QR kartu peserta/ })).toBeVisible();
  const code = ((await card.getByLabel("Kode kartu").textContent()) ?? "").trim();
  expect(code).toMatch(/^[A-Z2-7]{4}-[A-Z2-7]{4}-[A-Z2-7]{4}$/);
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

  // Pengawas: kode salah ditolak, kode kartu dicatat, kehadiran muncul di monitor.
  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/ujian/${scheduleId}`);
  await expect(page.getByText("0 dari 1 peserta hadir.")).toBeVisible();
  await page.getByLabel("Kode kartu").fill("AAAA-BBBB-CCCC");
  await page.getByRole("button", { name: "Catat hadir", exact: true }).click();
  await expect(page.getByText("Kode kartu tidak dikenal di jadwal ini.")).toBeVisible();
  await page.getByLabel("Kode kartu").fill(code.toLowerCase());
  await page.getByLabel("Kode kartu").press("Enter");
  await expect(page.getByText("1 dari 1 peserta hadir.")).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: `Peserta Hadir ${stamp}` })).not.toContainText("Belum hadir");

  // Kartu menampilkan status hadir dan ujian kini dapat dimulai.
  await p.reload();
  await p.getByRole("button", { name: "Tampilkan kartu peserta" }).click();
  await expect(p.getByRole("region", { name: "Kartu peserta" }).getByText(/^Hadir \d{1,2} [A-Z][a-z]{2} \d{4}/)).toBeVisible();
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByRole("heading", { name: "Tes Ketelitian & Kecepatan" })).toBeVisible();
  await phone.close();
});
