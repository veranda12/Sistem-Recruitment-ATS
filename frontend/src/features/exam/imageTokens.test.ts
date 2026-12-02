import { describe, expect, it } from "vitest";
import { imageUrl, splitImageTokens } from "./imageTokens";

const A = "0f8fad5b-d9cb-469f-a165-70867728950e";
const B = "7C9E6679-7425-40DE-944B-E07FC1F90AE7";

describe("splitImageTokens", () => {
  it("memisahkan teks dan gambar sesuai urutan", () => {
    expect(splitImageTokens(`Pola berikutnya? [gambar:${A}] pilih satu`)).toEqual([
      { kind: "text", text: "Pola berikutnya? " },
      { kind: "image", id: A },
      { kind: "text", text: " pilih satu" },
    ]);
  });
  it("token di awal/akhir, beberapa token, dan huruf besar dinormalkan", () => {
    expect(splitImageTokens(`[gambar:${A}][gambar:${B}]`)).toEqual([
      { kind: "image", id: A },
      { kind: "image", id: B.toLowerCase() },
    ]);
  });
  it("teks tanpa token atau token rusak tetap teks", () => {
    expect(splitImageTokens("2 + 2 = ?")).toEqual([{ kind: "text", text: "2 + 2 = ?" }]);
    expect(splitImageTokens("[gambar:123]")).toEqual([{ kind: "text", text: "[gambar:123]" }]);
    expect(splitImageTokens("")).toEqual([]);
  });
  it("HTML tidak ditafsirkan (tetap segmen teks)", () => {
    expect(splitImageTokens("<img src=x onerror=alert(1)>")).toEqual([{ kind: "text", text: "<img src=x onerror=alert(1)>" }]);
  });
});

describe("imageUrl", () => {
  it("peserta lewat percobaan, staf lewat pratinjau", () => {
    expect(imageUrl(A, "att-1")).toBe(`/api/v1/exam-attempts/att-1/images/${A}`);
    expect(imageUrl(A)).toBe(`/api/v1/exam-images/${A}`);
  });
});
