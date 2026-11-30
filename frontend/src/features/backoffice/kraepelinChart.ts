// Geometri grafik kurva kerja Kraepelin (SVG tanpa library). Modul murni agar skala dan garis tren dapat diuji.

export type ChartBox = { width: number; height: number; pad: { left: number; right: number; top: number; bottom: number } };

export type CurveGeometry = {
  points: { x: number; y: number; column: number; answered: number }[];
  path: string;
  trend: { x1: number; y1: number; x2: number; y2: number };
  yMax: number;
  yTicks: number[];
};

/** Skala Y dibulatkan ke atas kelipatan 5 dari max(jawaban, jumlah baris), sehingga kolom penuh menyentuh batas yang jelas. */
export function curveGeometry(answered: number[], rows: number, intercept: number, slope: number, box: ChartBox): CurveGeometry {
  const n = answered.length;
  const yMax = Math.max(5, Math.ceil(Math.max(rows, ...answered) / 5) * 5);
  const w = box.width - box.pad.left - box.pad.right;
  const h = box.height - box.pad.top - box.pad.bottom;
  const x = (col: number) => box.pad.left + (n <= 1 ? w / 2 : ((col - 1) / (n - 1)) * w);
  const y = (v: number) => box.pad.top + h - (Math.min(Math.max(v, 0), yMax) / yMax) * h;
  const points = answered.map((a, i) => ({ x: x(i + 1), y: y(a), column: i + 1, answered: a }));
  const path = points.map((p, i) => `${i ? "L" : "M"}${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");
  const trend = { x1: x(1), y1: y(intercept + slope), x2: x(n), y2: y(intercept + slope * n) };
  const yTicks = [0, yMax / 2, yMax].map((t) => Math.round(t));
  return { points, path, trend, yMax, yTicks };
}
