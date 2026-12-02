import { describe, expect, it } from "vitest";
import { qrDataUrl } from "./ExamCard";

describe("qrDataUrl", () => {
  it("menghasilkan gambar data URL untuk kode kartu", () => {
    expect(qrDataUrl("ABCD-EFGH-IJKL")).toMatch(/^data:image\/gif;base64,/);
  });
  it("kode berbeda menghasilkan gambar berbeda", () => {
    expect(qrDataUrl("ABCD-EFGH-IJKL")).not.toBe(qrDataUrl("ABCD-EFGH-IJKM"));
  });
});
