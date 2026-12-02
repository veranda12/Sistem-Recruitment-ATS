import { expect, test } from "@playwright/test";
import { resolve } from "node:path";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-3c: gambar soal (figural). Staf mengunggah gambar contoh orisinal lewat UI, soal merujuk token,
// peserta di ponsel melihat gambar pada pertanyaan dan opsi.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;
const dir = resolve(process.cwd(), "../docs/contoh-soal-gambar");

test("staf mengunggah gambar soal, peserta melihat soal bergambar di ponsel", async ({ browser, page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);

  await login(page, "penguji@arunika.example");
  await page.goto("/staf/bank-soal");
  await page.getByLabel(/Nama bank baru/).fill(`Figural ${stamp}`);
  await page.getByRole("button", { name: "Buat bank" }).click();
  await page.getByRole("listitem").filter({ hasText: `Figural ${stamp}` }).getByRole("button", { name: "Buka" }).click();
  const files = ["1-soal.png", "1-opsi-a.png", "1-opsi-b.png", "1-opsi-c.png", "1-opsi-d.png"];
  for (const f of files) {
    await page.locator('input[type="file"][accept^="image/"]').setInputFiles(resolve(dir, f));
    await expect(page.getByRole("list", { name: "Gambar bank soal" }).getByText(f)).toBeVisible();
  }
  // Pratinjau staf: gambar tampil (dimuat dari endpoint staf).
  const thumbs = page.getByRole("list", { name: "Gambar bank soal" }).getByRole("img");
  await expect(thumbs).toHaveCount(5);
  expect(await thumbs.first().evaluate((el) => (el as HTMLImageElement).naturalWidth)).toBeGreaterThan(0);

  // Token diambil lewat API (sama dengan isi kolom token di layar), lalu CSV diimpor lewat UI.
  const ex = await Api.login("penguji@arunika.example");
  const banks = (await ex.call("GET", "/exam-banks")).body.banks as { id: string; name: string }[];
  const bankId = banks.find((b) => b.name === `Figural ${stamp}`)!.id;
  const imgs = (await ex.call("GET", `/exam-banks/${bankId}/images`)).body.items as { fileName: string; token: string }[];
  const tok = (f: string) => imgs.find((i) => i.fileName === f)!.token;
  await expect(page.getByText(tok("1-soal.png"))).toBeVisible();
  const csv = `jenis;pertanyaan;opsi;kunci;bobot\ntunggal;Gambar mana yang melanjutkan pola? ${tok("1-soal.png")};${["a", "b", "c", "d"].map((x) => tok(`1-opsi-${x}.png`)).join("|")};B;1`;
  await page.getByLabel(/Isi CSV/).fill(csv);
  await page.getByRole("button", { name: "Pratinjau" }).click();
  await expect(page.getByText("1 baris valid")).toBeVisible();
  await page.getByRole("button", { name: "Impor 1 soal" }).click();
  await expect(page.getByText("1 soal diimpor.")).toBeVisible();
  const qrow = page.getByRole("row").filter({ hasText: "Gambar mana yang melanjutkan pola?" });
  await expect(qrow.getByRole("img")).toHaveCount(1);

  const qs = (await ex.call("GET", `/exam-banks/${bankId}/questions`)).body.questions as { versionId: string }[];
  const key = `figural-${stamp}`;
  expect((await ex.call("POST", `/exam-packages/${key}/versions`, { name: `Figural ${stamp}`, questionVersionIds: [qs[0]!.versionId], durationMinutes: 10, passScore: 50 })).status).toBe(201);
  const email = `figural.${stamp}@contoh.test`;
  const { applicationId } = await candidateWithApplication(email, `3201014510${stamp}`, `Peserta Figural ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Figural ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
  expect((await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] })).body.results[0].outcome).toBe("invited");

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByRole("heading", { name: "Soal 1 dari 1" })).toBeVisible({ timeout: 15_000 });
  const stemImg = p.getByRole("img", { name: "Soal 1, gambar 1" });
  await expect(stemImg).toBeVisible();
  await expect.poll(() => stemImg.evaluate((el) => (el as HTMLImageElement).naturalWidth)).toBeGreaterThan(0);
  for (const l of ["A", "B", "C", "D"]) await expect(p.getByRole("img", { name: `Pilihan ${l}, gambar 1` })).toBeVisible();
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  // Jawab benar: opsi bergambar empat titik (1-opsi-b) -- dicari dari src gambar karena opsi diacak.
  const want = imgs.find((i) => i.fileName === "1-opsi-b.png")!.token.slice(8, -1);
  await p.locator(`label:has(img[src$="${want}"])`).tap();
  await p.getByRole("button", { name: "Kirim", exact: true }).tap();
  await p.getByRole("dialog").getByRole("button", { name: "Kirim jawaban" }).tap();
  await expect(p.getByRole("heading", { name: "Bukti penerimaan jawaban" })).toBeVisible({ timeout: 30_000 });
  await phone.close();
  const mon = await hr.call("GET", `/exam-schedules/${sch.body.id}/monitor`);
  expect(mon.body.participants[0].score).toBe(100);
});
