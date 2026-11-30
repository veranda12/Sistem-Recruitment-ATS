import { describe, expect, it } from "vitest";
import { sameValue } from "./autosave";
import { appendDigit, columnAt, fallbackStart, practiceDigits, practiceScore, removeDigit, rowAnswer } from "./kraepelin";

describe("sameValue untuk jawaban kolom", () => {
  it("membedakan deret, dan deret kosong sama dengan kosong", () => {
    expect(sameValue({ digits: "123" }, { digits: "123" })).toBe(true);
    expect(sameValue({ digits: "123" }, { digits: "124" })).toBe(false);
    expect(sameValue({ digits: "12" }, { digits: "123" })).toBe(false);
    expect(sameValue({ digits: "" }, null)).toBe(true);
    expect(sameValue({ digits: "1" }, { text: "1" })).toBe(false);
  });
});

describe("columnAt", () => {
  const t0 = 1_000_000;
  it("kolom pertama penuh saat mulai", () => {
    expect(columnAt(t0, t0, 15, 40)).toEqual({ index: 0, remainingMs: 15_000, done: false });
  });
  it("pindah kolom tepat di batas waktu", () => {
    expect(columnAt(t0, t0 + 14_999, 15, 40).index).toBe(0);
    expect(columnAt(t0, t0 + 15_000, 15, 40)).toEqual({ index: 1, remainingMs: 15_000, done: false });
    expect(columnAt(t0, t0 + 22_500, 15, 40)).toEqual({ index: 1, remainingMs: 7_500, done: false });
  });
  it("selesai setelah kolom terakhir", () => {
    expect(columnAt(t0, t0 + 40 * 15_000 - 1, 15, 40).index).toBe(39);
    expect(columnAt(t0, t0 + 40 * 15_000, 15, 40)).toEqual({ index: 40, remainingMs: 0, done: true });
  });
  it("jam mundur tidak menghasilkan kolom negatif", () => {
    expect(columnAt(t0, t0 - 5_000, 15, 40)).toEqual({ index: 0, remainingMs: 15_000, done: false });
  });
});

describe("fallbackStart", () => {
  it("belum ada jawaban: belum mulai", () => {
    expect(fallbackStart([null, "", undefined], 15, 100_000)).toBeNull();
  });
  it("lanjut dari kolom sesudah kolom terakhir yang terisi, dengan waktu penuh", () => {
    const now = 1_000_000;
    const s = fallbackStart(["123", null, "45", null, null], 15, now)!;
    expect(columnAt(s, now, 15, 5)).toEqual({ index: 3, remainingMs: 15_000, done: false });
  });
  it("kolom terakhir terisi: langsung selesai", () => {
    const now = 1_000_000;
    expect(columnAt(fallbackStart(["1", "2"], 10, now)!, now, 10, 2).done).toBe(true);
  });
});

describe("input digit", () => {
  it("menambah, membatasi jumlah baris, dan menolak bukan digit", () => {
    expect(appendDigit("12", "3", 5)).toBe("123");
    expect(appendDigit("12345", "6", 5)).toBe("12345");
    expect(appendDigit("1", "a", 5)).toBe("1");
    expect(appendDigit("1", "12", 5)).toBe("1");
    expect(removeDigit("123")).toBe("12");
    expect(removeDigit("")).toBe("");
  });
});

describe("latihan", () => {
  it("jawaban baris = digit terakhir jumlah", () => {
    expect(rowAnswer("3572", 0)).toBe(8);
    expect(rowAnswer("3572", 1)).toBe(2);
    expect(rowAnswer("99", 0)).toBe(8);
  });
  it("deret latihan rows+1 angka 1 sampai 9", () => {
    let i = 0;
    const seq = [0, 0.999, 0.5];
    const d = practiceDigits(10, () => seq[i++ % 3]!);
    expect(d).toHaveLength(11);
    expect(d).toMatch(/^[1-9]+$/);
    expect(d.slice(0, 3)).toBe("195");
  });
  it("menghitung benar dan salah", () => {
    expect(practiceScore("3572", "829")).toEqual({ correct: 3, wrong: 0 });
    expect(practiceScore("3572", "81")).toEqual({ correct: 1, wrong: 1 });
  });
});
