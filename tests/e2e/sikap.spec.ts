import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Pekerjaan 1-3b: Sikap Kerja / SJT. Staf mengimpor CSV dan menerbitkan paket lewat UI; kandidat menjawab di ponsel.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";
const day = 24 * 60 * 60 * 1000;

const csv = [
  "jenis;pertanyaan;opsi;kunci;bobot;rubrik;dimensi;pasangan",
  "sikap;Saya datang tepat waktu;STS|TS|N|S|SS;1|2|3|4|5;1;;Disiplin;D1",
  "sikap;Saya sering terlambat;STS|TS|N|S|SS;5|4|3|2|1;1;;Disiplin;D1",
  "sjt;Rekan tidak memakai APD. Apa yang Anda lakukan?;Diam saja|Tegur baik-baik|Lapor atasan|Ikut tidak memakai;1|4|3|0;2;;K3;",
].join("\n");
const pick: Record<string, string> = { "Saya datang tepat waktu": "S", "Saya sering terlambat": "TS", "Rekan tidak memakai APD. Apa yang Anda lakukan?": "Lapor atasan" };
const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

test("staf mengimpor soal sikap, kandidat menjawab di ponsel, staf melihat profil dimensi", async ({ browser, page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).slice(-6);
  const key = `sikap-${stamp}`;

  // Staf (examiner): impor CSV dengan pratinjau, lalu terbitkan paket baru berisi ketiga soal.
  await login(page, "penguji@arunika.example");
  await page.goto("/staf/bank-soal");
  await page.getByLabel(/Nama bank baru/).fill(`Sikap UI ${stamp}`);
  await page.getByRole("button", { name: "Buat bank" }).click();
  await page.getByRole("listitem").filter({ hasText: `Sikap UI ${stamp}` }).getByRole("button", { name: "Buka" }).click();
  await page.getByLabel(/Isi CSV/).fill(csv);
  await page.getByRole("button", { name: "Pratinjau" }).click();
  await expect(page.getByText("3 baris valid")).toBeVisible();
  await page.getByRole("button", { name: "Impor 3 soal" }).click();
  await expect(page.getByText("3 soal diimpor.")).toBeVisible();
  const rows = page.getByRole("row").filter({ hasText: "Sikap" });
  await expect(rows.filter({ hasText: "Poin 5/4/3/2/1 · Disiplin · pasangan D1" })).toBeVisible();
  for (const cb of await page.getByRole("checkbox", { name: /Pilih soal/ }).all()) await cb.check();
  await page.getByLabel(/Kunci paket/).first().selectOption({ label: "Paket baru..." });
  await page.getByLabel(/Kunci paket baru/).fill(key);
  await page.getByLabel(/Nama paket/).fill(`Sikap Kerja ${stamp}`);
  await page.getByLabel(/Ambang lulus/).fill("70");
  await page.getByRole("button", { name: "Terbitkan versi baru" }).click();
  await expect(page.getByText(`Paket ${key} versi 1 diterbitkan`)).toBeVisible();

  // Kandidat di tahap Ujian diundang ke jadwal paket itu.
  const email = `sikap.${stamp}@contoh.test`;
  const { applicationId } = await candidateWithApplication(email, `3201014509${stamp}`, `Peserta Sikap ${stamp}`);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  expect((await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version })).status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  const sch = await hr.call("POST", "/exam-schedules", { packageKey: key, name: `Sikap ${stamp}`, opensAt: new Date(Date.now() - 30 * day).toISOString(), closesAt: new Date(Date.now() + 2 * day).toISOString() });
  expect(sch.status).toBe(201);
  expect((await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] })).body.results[0].outcome).toBe("invited");

  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  for (let i = 0; i < 3; i++) {
    // Pemuatan ruang ujian pertama bisa lebih dari 5 detik saat seluruh suite berjalan.
    await expect(p.getByRole("heading", { name: `Soal ${i + 1} dari 3` })).toBeVisible({ timeout: i === 0 ? 15_000 : 5_000 });
    await expect(p.getByText("Tidak ada jawaban benar atau salah.")).toBeVisible();
    const stem = ((await p.locator("#soal p.whitespace-pre-line").textContent()) ?? "").trim();
    const want = pick[stem];
    expect(want, `soal tidak dikenal: ${stem}`).toBeTruthy();
    if (stem.startsWith("Saya")) {
      // Skala tidak diacak: STS sampai SS berurutan A sampai E.
      await expect(p.getByRole("radio").first()).toHaveAccessibleName("A. STS");
      await expect(p.getByRole("radio").last()).toHaveAccessibleName("E. SS");
    }
    await p.getByRole("radio", { name: new RegExp(`^[A-J]\\. ${esc(want!)}$`) }).check();
    if (i < 2) await p.getByRole("button", { name: "Berikutnya" }).tap();
  }
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await p.getByRole("button", { name: "Kirim", exact: true }).tap();
  await p.getByRole("dialog").getByRole("button", { name: "Kirim jawaban" }).tap();
  await expect(p.getByRole("heading", { name: "Bukti penerimaan jawaban" })).toBeVisible({ timeout: 30_000 });
  await phone.close();

  // Skor = (0,8 + 0,8 + 0,75 x 2) / 4 = 77,5; Disiplin 80, K3 75, konsistensi 100.
  const staff = await (await browser.newContext()).newPage();
  await login(staff, "hr.ops@arunika.example");
  await staff.goto(`/staf/ujian/${sch.body.id}`);
  const prow = staff.getByRole("row").filter({ hasText: `Peserta Sikap ${stamp}` });
  await expect(prow).toContainText("77.5");
  await prow.getByRole("link", { name: "Hasil Sikap Kerja" }).click();
  await expect(staff.getByRole("heading", { name: /Hasil Sikap Kerja P-/ })).toBeVisible();
  await expect(staff.getByText(`Peserta Sikap ${stamp}`)).toHaveCount(0);
  await expect(staff.getByText("memenuhi ambang 70")).toBeVisible();
  const prof = staff.getByRole("list", { name: "Skor per dimensi" });
  await expect(prof.getByRole("listitem").filter({ hasText: "Disiplin" })).toContainText("80");
  await expect(prof.getByRole("listitem").filter({ hasText: "K3" })).toContainText("75");
  await expect(staff.getByText("dari 1 pasangan pernyataan")).toBeVisible();
});
