import { expect, test } from "@playwright/test";
import { verifiedCandidate } from "./api";
import { login } from "./helpers";

// Paket 4: pengumuman bertarget dan persetujuan talent pool.

test("staf menerbitkan pengumuman track: tampil di portal desktop dan ponsel sebagai teks", async ({ page, browser }) => {
  test.setTimeout(60_000);
  const stamp = String(Date.now()).slice(-5);
  const title = `Info Operator ${stamp}`;
  const body = `<script>window.__xss = 1</script><b>Bawa KTP asli</b> saat psikotes ${stamp}.`;

  await login(page, "hr.ops@arunika.example");
  await page.goto("/staf/pengumuman");
  await page.getByRole("button", { name: "Buat pengumuman" }).click();
  const dlg = page.getByRole("dialog", { name: "Buat pengumuman" });
  await dlg.getByLabel(/^Judul/).fill(title);
  await dlg.getByLabel(/^Isi/).fill(body);
  await dlg.getByLabel(/^Sasaran/).selectOption("track");
  await dlg.getByLabel(/^Track/).selectOption("OPERATOR");
  await dlg.getByRole("button", { name: "Simpan" }).click();
  await expect(dlg).toBeHidden();
  const row = page.getByRole("listitem").filter({ hasText: title });
  await expect(row).toContainText("Draft");
  await row.getByRole("button", { name: `Terbitkan ${title}` }).click();
  const pub = page.getByRole("dialog", { name: `Terbitkan ${title}` });
  await expect(pub.getByRole("checkbox")).not.toBeChecked();
  await pub.getByRole("button", { name: "Terbitkan" }).click();
  await expect(pub).toBeHidden();
  await expect(row).toContainText("Terbit");

  // Portal desktop: tampil, isi sebagai teks; skrip tidak dieksekusi dan tag tidak dirender.
  const visitor = await (await browser.newContext()).newPage();
  await visitor.goto("/");
  const card = visitor.getByRole("listitem").filter({ hasText: title });
  await expect(card).toBeVisible();
  await expect(card).toContainText("<script>window.__xss = 1</script><b>Bawa KTP asli</b>");
  await expect(card.locator("script, b")).toHaveCount(0);
  expect(await visitor.evaluate(() => (window as unknown as { __xss?: number }).__xss)).toBeUndefined();
  // Filter track lain tidak menampilkan pengumuman track Operator.
  await visitor.goto("/?track=STAFF");
  await expect(visitor.getByText(title)).toHaveCount(0);

  // Portal ponsel 390 px: tampil tanpa scroll horizontal.
  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
  const p = await phone.newPage();
  await p.goto("/");
  await expect(p.getByRole("listitem").filter({ hasText: title })).toBeVisible();
  expect(await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await phone.close();
});

test("kandidat masuk lalu mencabut talent pool; status bertahan setelah muat ulang", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const email = `talentpool.${stamp}@contoh.test`;
  await verifiedCandidate(email, `32010145076${stamp}`, `Kandidat Talent ${stamp}`);
  await login(page, email);
  await page.goto("/akun/profil");
  const box = page.getByRole("checkbox", { name: /Saya setuju masuk talent pool/ });
  await expect(box).not.toBeChecked();
  await expect(page.getByText(/Status: tidak setuju\./)).toBeVisible();

  await box.check();
  await expect(page.getByText(/Status: setuju sejak/)).toBeVisible();
  await page.reload();
  await expect(page.getByRole("checkbox", { name: /Saya setuju masuk talent pool/ })).toBeChecked();

  await page.getByRole("checkbox", { name: /Saya setuju masuk talent pool/ }).uncheck();
  await expect(page.getByText(/Status: tidak setuju\./)).toBeVisible();
  await page.reload();
  await expect(page.getByRole("checkbox", { name: /Saya setuju masuk talent pool/ })).not.toBeChecked();
});
