import { expect, test } from "@playwright/test";
import { Api } from "./api";
import { login } from "./helpers";

// Kunci di daftar bank soal ditampilkan sebagai huruf + teks opsi: paket diterbitkan dengan opsi diacak per peserta,
// jadi staf yang menguji dengan kunci harus mencocokkan teks, bukan huruf di layar peserta.

test("kunci pilihan di daftar bank tampil dengan teks opsi", async ({ page }) => {
  const stamp = String(Date.now()).slice(-6);
  const nama = `Kunci teks ${stamp}`;
  const ex = await Api.login("penguji@arunika.example");
  const bank = await ex.call("POST", "/exam-banks", { name: nama, category: "Umum" });
  expect(bank.status).toBe(201);
  const csv = [
    "jenis;pertanyaan;opsi;kunci;bobot",
    "tunggal;Hook penyimpan referensi DOM?;useReducer|useRef|useMemo;B;1",
    "jamak;Praktik React modern;Class component|Hooks|Mutasi state langsung|Komposisi;B,D;2",
  ].join("\n");
  const pv = await ex.call("POST", `/exam-banks/${bank.body.id}/import/preview`, { content: csv });
  expect(pv.body.valid).toBe(true);
  expect((await ex.call("POST", `/exam-banks/${bank.body.id}/import`, { content: csv, digest: pv.body.digest })).status).toBe(201);

  await login(page, "penguji@arunika.example");
  await page.goto("/staf/bank-soal");
  await page.getByRole("listitem").filter({ hasText: nama }).getByRole("button", { name: "Buka" }).click();
  await expect(page.getByText(/Huruf kunci mengikuti urutan opsi di bank soal/)).toBeVisible();
  const tunggal = page.getByRole("row").filter({ hasText: "Hook penyimpan referensi DOM?" });
  await expect(tunggal).toContainText("B. useRef");
  await expect(tunggal).not.toContainText("A. useReducer");
  const jamak = page.getByRole("row").filter({ hasText: "Praktik React modern" });
  await expect(jamak).toContainText("B. Hooks");
  await expect(jamak).toContainText("D. Komposisi");
});
