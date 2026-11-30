import { expect, test, type Page } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Paket 6: psikotes Kraepelin/Pauli digital. 5 kolom x 10 baris, 10 detik per kolom agar uji tidak lama.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;

/** Bank + soal Kraepelin + paket + jadwal lewat API, lalu kandidat di tahap Ujian diundang. */
async function kraepelinInvite(stamp: string, email: string, nik: string) {
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: `Psikotes ${stamp}`, category: "Psikotes" });
  expect(bank.status).toBe(201);
  const qv = await ex.call("POST", `/exam-banks/${bank.body.id}/kraepelin`, { stem: "Jumlahkan dua angka berdekatan.", columns: 5, rows: 10, secondsPerColumn: 10 });
  expect(qv.status).toBe(201);
  const key = `kraepelin-${stamp}`;
  const pub = await ex.call("POST", `/exam-packages/${key}/versions`, { name: `Kraepelin ${stamp}`, questionVersionIds: [qv.body.id], durationMinutes: 10, passScore: 0 });
  expect(pub.status).toBe(201);
  const { applicationId } = await candidateWithApplication(email, nik, `Peserta Kraepelin ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Psikotes ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
  expect(sch.status).toBe(201);
  const inv = await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] });
  expect(inv.body.results[0].outcome).toBe("invited");
  return { scheduleId: sch.body.id as string, applicationId };
}

/** Deret kolom yang sedang tampil, dibaca dari layar (angka di kolom kiri daftar). */
async function shownDigits(page: Page): Promise<string> {
  const items = page.getByRole("list", { name: "Kolom angka" }).locator("li > span:first-child");
  return (await items.allTextContents()).join("");
}

const answerOf = (digits: string, row: number) => String((Number(digits[row]) + Number(digits[row + 1])) % 10);

test("staf membuat soal dan paket Kraepelin dari bank soal", async ({ page }) => {
  const stamp = String(Date.now()).slice(-6);
  await login(page, "penguji@arunika.example");
  await page.goto("/staf/bank-soal");
  await page.getByLabel(/Nama bank baru/).fill(`Psikotes UI ${stamp}`);
  await page.getByRole("button", { name: "Buat bank" }).click();
  await page.getByRole("listitem").filter({ hasText: `Psikotes UI ${stamp}` }).getByRole("button", { name: "Buka" }).click();

  await page.getByLabel(/^Kolom/).fill("5");
  await page.getByLabel(/^Baris/).fill("10");
  await page.getByLabel(/^Detik\/kolom/).fill("10");
  await page.getByRole("button", { name: "Tambah soal Kraepelin" }).click();
  const row = page.getByRole("row").filter({ hasText: "5 kolom x 10 baris, 10 detik/kolom" });
  await expect(row).toBeVisible();
  await expect(row).toContainText("Kraepelin");

  await row.getByRole("checkbox").check();
  await page.getByLabel(/Kunci paket/).first().selectOption({ label: "Paket baru..." });
  await page.getByLabel(/Kunci paket baru/).fill(`kraepelin-ui-${stamp}`);
  await page.getByLabel(/Nama paket/).fill(`Kraepelin UI ${stamp}`);
  // 5 x 10 detik + 3 menit = 230 detik: minimal 4 menit.
  await expect(page.getByText("Durasi minimal 4 menit")).toBeVisible();
  await page.getByLabel(/Durasi \(menit\)/).fill("3");
  await page.getByRole("button", { name: "Terbitkan versi baru" }).click();
  await expect(page.getByText(/Durasi minimal 4 menit untuk 5 kolom x 10 detik/)).toBeVisible();
  await page.getByLabel(/Durasi \(menit\)/).fill("4");
  await page.getByRole("button", { name: "Terbitkan versi baru" }).click();
  await expect(page.getByText(`Paket kraepelin-ui-${stamp} versi 1 diterbitkan`)).toBeVisible();
});

test("peserta di ponsel mengerjakan Kraepelin, kolom berpindah otomatis, staf melihat kurva kerja", async ({ browser, page }) => {
  test.setTimeout(150_000);
  const stamp = String(Date.now()).slice(-6);
  const email = `kraepelin.${stamp}@contoh.test`;
  const { scheduleId } = await kraepelinInvite(stamp, email, `3201014507${stamp}`);

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByRole("heading", { name: "Tes Kraepelin" })).toBeVisible();
  await expect(p.getByText("Ada 5 kolom. Setiap kolom 10 detik")).toBeVisible();

  // Latihan: tidak dinilai, tidak dikirim. Muat ulang kembali ke instruksi (latihan tidak disimpan).
  await p.getByRole("button", { name: "Coba kolom latihan" }).click();
  await expect(p.getByRole("heading", { name: "Latihan", exact: true })).toBeVisible();
  await expect(p.getByText("30 detik")).toBeVisible();
  const pd = await shownDigits(p);
  await p.getByRole("group", { name: "Papan angka" }).getByRole("button", { name: answerOf(pd, 0), exact: true }).tap();
  await expect(p.getByLabel(`Jawaban baris 1: ${answerOf(pd, 0)}`)).toBeVisible();
  await p.reload();
  await expect(p.getByRole("heading", { name: "Tes Kraepelin" })).toBeVisible();

  await p.getByRole("button", { name: "Mulai tes" }).click();
  await expect(p.getByRole("heading", { name: "Kolom 1 dari 5" })).toBeVisible();
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  // Kolom 1: 10 jawaban benar lewat papan angka; satu salah lalu dihapus.
  const d1 = await shownDigits(p);
  const pad = p.getByRole("group", { name: "Papan angka" });
  await pad.getByRole("button", { name: String((Number(answerOf(d1, 0)) + 1) % 10), exact: true }).tap();
  await pad.getByRole("button", { name: "Hapus" }).tap();
  for (let i = 0; i < 10; i++) await pad.getByRole("button", { name: answerOf(d1, i), exact: true }).tap();
  await expect(p.getByText("Baris 10 dari 10")).toBeVisible();

  // Pindah kolom otomatis setelah 10 detik; deret berbeda.
  await expect(p.getByRole("heading", { name: "Kolom 2 dari 5" })).toBeVisible({ timeout: 15_000 });
  const d2 = await shownDigits(p);
  expect(d2).not.toBe(d1);
  for (let i = 0; i < 3; i++) await pad.getByRole("button", { name: answerOf(d2, i), exact: true }).tap();

  // Kolom terakhir habis: jawaban dikirim otomatis dan bukti penerimaan tampil.
  await expect(p.getByRole("heading", { name: "Bukti penerimaan jawaban" })).toBeVisible({ timeout: 60_000 });
  await expect(p.getByText("2 dari 5")).toBeVisible();
  await phone.close();

  // Staf: monitor menandai "Perlu ditinjau", halaman hasil menampilkan metrik dan kurva tanpa identitas.
  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/ujian/${scheduleId}`);
  const prow = page.getByRole("row").filter({ hasText: `Peserta Kraepelin ${stamp}` });
  await expect(prow).toContainText("Perlu ditinjau");
  await prow.getByRole("link", { name: "Hasil Kraepelin" }).click();
  await expect(page.getByRole("heading", { name: /Hasil Kraepelin P-/ })).toBeVisible();
  await expect(page.getByText(`Peserta Kraepelin ${stamp}`)).toHaveCount(0);
  await expect(page.getByRole("img", { name: "Kurva kerja: jumlah jawaban per kolom" })).toBeVisible();
  // 13 jawaban benar dari 5 kolom: kecepatan 2,6; ketelitian 100%.
  await expect(page.getByText("2,6", { exact: true })).toBeVisible();
  await expect(page.getByText("100%", { exact: true })).toBeVisible();
  const c1 = page.getByRole("row").filter({ has: page.getByRole("cell", { name: "1", exact: true }) }).first();
  await expect(c1).toContainText("10");
});
