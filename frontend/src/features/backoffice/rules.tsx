import type { ApiError, Schemas } from "../../lib/api";

// Label rule workflow (pekerjaan 2-8): operator, nilai kode, dan kalimat syarat yang belum terpenuhi.
type UnmetCond = Schemas["UnmetCond"];

export const opLabel: Record<string, string> = {
  eq: "sama dengan",
  neq: "tidak sama dengan",
  gt: "lebih dari",
  gte: "minimal",
  lt: "kurang dari",
  lte: "maksimal",
  in: "salah satu dari",
};

const codeLabel: Record<string, string> = {
  SMA_SMK: "SMA/SMK",
  S1_D4: "S1/D4",
  OPERATOR: "Operator",
  STAFF: "Staff",
  MT_S1_D4: "Management Trainee S1/D4",
  HIJAU: "Hijau",
  KUNING: "Kuning",
  MERAH: "Merah",
  fit: "Fit",
  fit_restricted: "Fit dengan pembatasan",
  unfit: "Unfit",
  approved: "disetujui",
  rejected: "ditolak",
  pending: "menunggu",
  graded: "dinilai",
  released: "dirilis",
};

export const valueLabel = (v: unknown): string => {
  if (Array.isArray(v)) return v.map(valueLabel).join(", ");
  if (v === true) return "Ya";
  if (v === false) return "Tidak";
  const s = String(v);
  return codeLabel[s] ?? s;
};

export const describeCond = (c: UnmetCond): string => `${c.label || c.field} ${opLabel[c.op] ?? c.op} ${valueLabel(c.value)}`;

/** Syarat yang belum terpenuhi dari galat guard_failed (error.details.unmet). */
export function unmetOf(err: ApiError | null): UnmetCond[] {
  if (!err || err.code !== "guard_failed") return [];
  const d = err.details as { unmet?: UnmetCond[] } | undefined;
  return Array.isArray(d?.unmet) ? d.unmet : [];
}

export function UnmetList({ items }: { items: UnmetCond[] }) {
  if (items.length === 0) return null;
  return (
    <ul className="mt-1 list-disc pl-5">
      {items.map((c, i) => (
        <li key={i}>{describeCond(c)}</li>
      ))}
    </ul>
  );
}
