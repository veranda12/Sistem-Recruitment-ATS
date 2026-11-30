import { describe, expect, it } from "vitest";
import { curveGeometry, type ChartBox } from "./kraepelinChart";

const box: ChartBox = { width: 440, height: 220, pad: { left: 40, right: 0, top: 10, bottom: 10 } };

describe("curveGeometry", () => {
  it("titik pertama di kiri, terakhir di kanan, nilai 0 di dasar dan yMax di puncak", () => {
    const g = curveGeometry([0, 15, 30], 30, 0, 0, box);
    expect(g.yMax).toBe(30);
    expect(g.points[0]).toMatchObject({ x: 40, y: 210, column: 1 });
    expect(g.points[1]).toMatchObject({ x: 240, y: 110 });
    expect(g.points[2]).toMatchObject({ x: 440, y: 10 });
    expect(g.path).toBe("M40.0,210.0 L240.0,110.0 L440.0,10.0");
    expect(g.yTicks).toEqual([0, 15, 30]);
  });
  it("garis tren mengikuti intercept + kemiringan x kolom", () => {
    // 10,12,14,16: intercept 8, kemiringan 2 -> kolom 1 = 10, kolom 4 = 16.
    const g = curveGeometry([10, 12, 14, 16], 20, 8, 2, box);
    expect(g.trend.y1).toBeCloseTo(g.points[0]!.y);
    expect(g.trend.y2).toBeCloseTo(g.points[3]!.y);
  });
  it("skala dibulatkan ke kelipatan 5 dan nilai di luar rentang dijepit", () => {
    const g = curveGeometry([3, 42], 40, -100, 0, box);
    expect(g.yMax).toBe(45);
    expect(g.trend.y1).toBe(210);
  });
  it("satu kolom tidak membagi dengan nol", () => {
    const g = curveGeometry([7], 10, 7, 0, box);
    expect(g.points[0]!.x).toBe(240);
    expect(Number.isFinite(g.trend.x2)).toBe(true);
  });
});
