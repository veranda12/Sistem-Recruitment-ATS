import { expect, request, test } from "@playwright/test";
import { Api, candidateWithApplication } from "./api";
import { login, logout } from "./helpers";

// Status penyedia email dan kirim ulang per kandidat (2-10c, BRD 2.5, UAT-11): token webhook dibuat di Komunikasi,
// penyedia melaporkan bounce, status tampil, HR mengirim ulang dari detail lamaran.
test("status email: bounce dari webhook tampil, HR mengirim ulang", async ({ page }) => {
  const stamp = String(Date.now()).slice(-5);
  const name = `Kandidat Email ${stamp}`;
  const { applicationId } = await candidateWithApplication(`status.email.${stamp}@contoh.test`, `32010145074${stamp}`, name);

  const admin = await Api.login("admin@arunika.example");
  type Row = { id: string; templateKey: string; toName: string | null; status: string; providerId: string | null };
  let row: Row | undefined;
  await expect
    .poll(async () => {
      const r = await admin.call("GET", "/admin/deliveries");
      row = (r.body.deliveries as Row[]).find((d) => d.templateKey === "application_submitted" && d.toName === name && d.status === "sent");
      return Boolean(row);
    })
    .toBe(true);

  await login(page, "admin@arunika.example");
  await page.goto("/staf/komunikasi");
  const tokens = page.getByRole("region", { name: "Token webhook status email" });
  await tokens.getByLabel("Nama klien").fill(`Webhook uji ${stamp}`);
  await tokens.getByRole("button", { name: "Buat token" }).click();
  const token = (await tokens.getByLabel("Token baru").textContent())?.trim() ?? "";
  expect(token.startsWith("atse_")).toBe(true);

  const hook = await request.newContext({ baseURL: "http://localhost:15173" });
  const r = await hook.post("/api/v1/integrations/email-events", {
    headers: { Authorization: `Bearer ${token}` },
    data: { events: [{ eventId: `bounce-${stamp}`, messageId: `<${row!.providerId}@ats.local>`, type: "bounced", code: "550 5.1.1 user unknown" }] },
  });
  expect(r.status()).toBe(200);
  expect((await r.json()).accepted).toBe(1);

  await page.reload();
  const line = page.getByRole("row").filter({ hasText: name }).filter({ hasText: "application_submitted" });
  await expect(line).toContainText("Ditolak (bounce) (5.1.1)");
  await expect(page.getByRole("region", { name: "Ringkasan per template" })).toContainText("Lamaran diterima");
  await logout(page);

  await login(page, "hr.ops@arunika.example");
  await page.goto(`/staf/lamaran/${applicationId}`);
  const hist = page.getByRole("region", { name: "Riwayat email kandidat" });
  const item = hist.getByRole("listitem").filter({ hasText: "Lamaran diterima" });
  await expect(item).toContainText("Ditolak (bounce) (5.1.1)");
  await item.getByRole("button", { name: "Kirim ulang" }).click();
  await expect(page.getByText("Email diantre untuk dikirim ulang")).toBeVisible();
  await expect(async () => {
    await page.reload();
    await expect(hist.getByText(/kirim ulang oleh/)).toBeVisible({ timeout: 2_000 });
  }).toPass({ timeout: 20_000 });
});
