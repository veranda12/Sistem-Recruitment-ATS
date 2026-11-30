import { expect, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login } from "./helpers";

// Paket 3: kebijakan perangkat per jadwal dan PIN sesi. Deteksi perangkat berasal dari browser (dapat dipalsukan);
// yang diuji di sini adalah instruksi untuk peserta jujur dan gerbang mulai, bukan anti-curang.

const UA_ANDROID = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36";

/** Lamaran di tahap Ujian lalu diundang ke jadwal baru. Jadwal dibuka 30 hari lalu agar tidak menjadi jadwal pertama
 *  di daftar (spec lain mengundang ke items[0] = jadwal seed). */
async function invitedToNewSchedule(email: string, nik: string, name: string, schedule: { name: string; devicePolicy: string; pinRequired: boolean }) {
  const { applicationId } = await candidateWithApplication(email, nik, name);
  const rec = await Api.login("rekruter.ops@arunika.example");
  const det = await rec.call("GET", `/applications/${applicationId}`);
  const tr = await rec.call("POST", `/applications/${applicationId}/transitions`, { kind: "manual", to: "ujian", reason: "Lolos berkas", expectedVersion: det.body.version });
  expect(tr.status).toBe(200);
  const hr = await Api.login("hr.ops@arunika.example");
  const day = 24 * 60 * 60 * 1000;
  const sch = await hr.call("POST", "/exam-schedules", {
    packageKey: "tes-dasar",
    opensAt: new Date(Date.now() - 30 * day).toISOString(),
    closesAt: new Date(Date.now() + 2 * day).toISOString(),
    ...schedule,
  });
  expect(sch.status).toBe(201);
  const inv = await hr.call("POST", `/exam-schedules/${sch.body.id}/invitations`, { applicationIds: [applicationId] });
  expect(inv.body.results[0].outcome).toBe("invited");
  return { scheduleId: sch.body.id as string };
}

test("ujian wajib Laptop/PC: ponsel mendapat instruksi, laptop dapat mulai", async ({ page, browser }) => {
  test.setTimeout(90_000);
  const stamp = String(Date.now()).slice(-5);
  const email = `laptop.${stamp}@contoh.test`;
  await invitedToNewSchedule(email, `32010145079${stamp}`, `Peserta Laptop ${stamp}`, { name: `Tes MT Laptop ${stamp}`, devicePolicy: "desktop_only", pinRequired: false });

  // (a) Ponsel 390 px: label kebijakan terlihat sebelum mulai; tombol mulai tidak memulai ujian.
  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, screen: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: UA_ANDROID });
  const p = await phone.newPage();
  await login(p, email);
  await p.goto("/akun/ujian");
  await expect(p.getByText("Wajib Laptop/PC (layar minimal 1024 px)")).toBeVisible();
  await p.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(p.getByText("Perangkat tidak sesuai")).toBeVisible();
  await expect(p.getByText(/wajib dikerjakan di Laptop\/PC dengan layar minimal 1024 px/)).toBeVisible();
  await expect(p).toHaveURL(/\/akun\/ujian$/);
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await phone.close();

  // (b) Laptop 1440 px: ujian berjalan, tombol layar penuh ditawarkan (tidak dipaksa).
  await login(page, email);
  await page.goto("/akun/ujian");
  await page.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(page).toHaveURL(/\/ujian\//);
  await expect(page.getByRole("heading", { name: /Soal 1 dari/ })).toBeVisible();
  const fullscreenSupported = await page.evaluate(() => document.fullscreenEnabled);
  await expect(page.getByRole("button", { name: "Masuk layar penuh" })).toHaveCount(fullscreenSupported ? 1 : 0);
});

test("staf membuat jadwal dengan kebijakan perangkat dan PIN dari form", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const local = (d: Date) => new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
  const day = 24 * 60 * 60 * 1000;
  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/ujian");
  await page.getByRole("button", { name: "Buat jadwal" }).click();
  const dlg = page.getByRole("dialog", { name: "Buat jadwal ujian" });
  await dlg.getByLabel(/Paket ujian/).selectOption("tes-dasar");
  await dlg.getByLabel(/Nama jadwal/).fill(`Sesi Form ${stamp}`);
  // Dibuka 30 hari lalu agar jadwal seed tetap pertama di daftar (spec lain bergantung padanya).
  await dlg.getByLabel(/Dibuka/).fill(local(new Date(Date.now() - 30 * day)));
  await dlg.getByLabel(/Ditutup/).fill(local(new Date(Date.now() + 2 * day)));
  await dlg.getByLabel(/Perangkat peserta/).selectOption("desktop_only");
  await dlg.getByLabel(/wajib memasukkan PIN sesi/).check();
  await dlg.getByRole("button", { name: "Buat jadwal" }).click();
  await expect(dlg).toBeHidden();
  const row = page.getByRole("listitem").filter({ hasText: `Sesi Form ${stamp}` });
  await expect(row).toContainText("Wajib Laptop/PC (layar minimal 1024 px) · memerlukan PIN sesi");
});

test("jadwal ber-PIN: pengawas menerbitkan PIN, PIN salah ditolak, PIN benar masuk", async ({ page, browser }) => {
  test.setTimeout(90_000);
  const stamp = String(Date.now()).slice(-5);
  const email = `pin.${stamp}@contoh.test`;
  const { scheduleId } = await invitedToNewSchedule(email, `32010145078${stamp}`, `Peserta PIN ${stamp}`, { name: `Sesi Ber-PIN ${stamp}`, devicePolicy: "any", pinRequired: true });

  // Pengawas (HR) menerbitkan PIN dari monitor jadwal; PIN tampil sekali.
  const hrPage = await (await browser.newContext()).newPage();
  await login(hrPage, "hr.ops@arunika.example");
  await hrPage.goto(`/staf/ujian/${scheduleId}`);
  await expect(hrPage.getByText("Belum diterbitkan. Peserta belum dapat mulai.")).toBeVisible();
  await hrPage.getByRole("button", { name: "Terbitkan PIN" }).click();
  await hrPage.getByRole("dialog", { name: "Terbitkan PIN sesi" }).getByRole("button", { name: "Terbitkan" }).click();
  const shown = hrPage.getByRole("status").filter({ hasText: "PIN sesi baru" });
  await expect(shown).toBeVisible();
  const pin = ((await shown.textContent()) ?? "").match(/\d{6}/)?.[0] ?? "";
  expect(pin).toMatch(/^\d{6}$/);
  await expect(hrPage.getByText("Belum diterbitkan. Peserta belum dapat mulai.")).toHaveCount(0);
  await expect(hrPage.getByRole("button", { name: "Ganti PIN" })).toBeVisible();

  await login(page, email);
  await page.goto("/akun/ujian");
  await expect(page.getByText("Memerlukan PIN sesi dari pengawas")).toBeVisible();
  const wrong = String((Number(pin) + 1) % 1_000_000).padStart(6, "0");
  await page.getByLabel(/PIN sesi/).fill(wrong);
  await page.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(page.getByText(/PIN sesi salah atau belum diterbitkan/)).toBeVisible();
  await expect(page).toHaveURL(/\/akun\/ujian$/);

  await page.getByLabel(/PIN sesi/).fill(pin);
  await page.getByRole("button", { name: "Mulai ujian" }).click();
  await expect(page).toHaveURL(/\/ujian\//);
  await expect(page.getByRole("heading", { name: /Soal 1 dari/ })).toBeVisible();
});
