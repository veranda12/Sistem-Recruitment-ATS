import { describe, expect, it } from "vitest";
import { sameValue } from "./autosave";
import { answeredCount, firstOpen, markAt, practicePairs, setMark, testRemaining } from "./ketelitian";

describe("testRemaining", () => {
  it("penuh saat mulai, berkurang, habis di batas, dan tidak bertambah bila jam mundur", () => {
    expect(testRemaining(1000, 1000, 60)).toBe(60_000);
    expect(testRemaining(1000, 31_000, 60)).toBe(30_000);
    expect(testRemaining(1000, 61_000, 60)).toBe(0);
    expect(testRemaining(1000, 99_000, 60)).toBe(0);
    expect(testRemaining(1000, 0, 60)).toBe(60_000);
  });
});

describe("setMark", () => {
  it("mengisi posisi, mengisi celah dengan '-', dan memangkas '-' di akhir", () => {
    expect(setMark("", 0, "S", 10)).toBe("S");
    expect(setMark("", 3, "B", 10)).toBe("---B");
    expect(setMark("S", 2, "S", 10)).toBe("S-S");
    expect(setMark("SBS", 1, "S", 10)).toBe("SSS");
  });
  it("memilih tanda yang sama lagi membatalkan", () => {
    expect(setMark("SBS", 2, "S", 10)).toBe("SB");
    expect(setMark("S", 0, "S", 10)).toBe("");
  });
  it("posisi di luar halaman diabaikan", () => {
    expect(setMark("SB", 5, "S", 5)).toBe("SB");
    expect(setMark("SB", -1, "S", 5)).toBe("SB");
  });
});

describe("hitungan dan pintasan", () => {
  it("menghitung terjawab dan pasangan pertama yang terbuka", () => {
    expect(answeredCount("S-B--S")).toBe(3);
    expect(markAt("S-B", 1)).toBeNull();
    expect(markAt("S-B", 2)).toBe("B");
    expect(firstOpen("S-B", 5)).toBe(1);
    expect(firstOpen("SBSBS", 5)).toBe(-1);
    expect(firstOpen("", 3)).toBe(0);
  });
  it("sameValue mengenali tanda", () => {
    expect(sameValue({ marks: "SB" }, { marks: "SB" })).toBe(true);
    expect(sameValue({ marks: "SB" }, { marks: "SS" })).toBe(false);
    expect(sameValue({ marks: "" }, null)).toBe(true);
  });
});

describe("practicePairs", () => {
  it("membuat pasangan 7 angka, beda tepat satu angka bila beda", () => {
    const ps = practicePairs(200);
    let diff = 0;
    for (const p of ps) {
      expect(p.left).toMatch(/^\d{7}$/);
      const n = [...p.left].filter((c, i) => c !== p.right[i]).length;
      expect(n === 0 || n === 1).toBe(true);
      if (n) diff++;
    }
    expect(diff).toBeGreaterThan(60);
    expect(diff).toBeLessThan(140);
  });
});
