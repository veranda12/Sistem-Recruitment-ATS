// Logika Ketelitian & Kecepatan di perangkat peserta. Modul murni agar bisa diuji dengan jam palsu.
// Timer total berjalan di perangkat (sama dengan Kraepelin); server menilai dan menandai pola waktu yang tidak wajar.

export type Mark = "S" | "B";

/** Sisa waktu tes (ms) sejak waktu mulai; 0 = habis. */
export function testRemaining(startedAt: number, now: number, seconds: number): number {
  return Math.max(0, startedAt + seconds * 1000 - Math.max(now, startedAt));
}

/** Pasang tanda pada pasangan ke-i halaman; posisi yang belum dijawab diisi "-". Memilih tanda yang sama lagi = batal. */
export function setMark(current: string, index: number, mark: Mark, size: number): string {
  if (index < 0 || index >= size) return current;
  const arr = current.padEnd(size, "-").slice(0, size).split("");
  arr[index] = arr[index] === mark ? "-" : mark;
  return arr.join("").replace(/-+$/, "");
}

export function markAt(current: string, index: number): Mark | null {
  const c = current[index];
  return c === "S" || c === "B" ? c : null;
}

export function answeredCount(marks: string): number {
  return (marks.match(/[SB]/g) ?? []).length;
}

/** Indeks pasangan pertama yang belum dijawab di halaman, atau -1 bila semua sudah. Dipakai pintasan keyboard S/B. */
export function firstOpen(marks: string, size: number): number {
  for (let i = 0; i < size; i++) if (!markAt(marks, i)) return i;
  return -1;
}

/** Pasangan latihan acak (tidak dikirim, tidak dinilai): separuh sama, separuh beda satu angka. */
export function practicePairs(count: number, rand: () => number = Math.random): { left: string; right: string }[] {
  const out: { left: string; right: string }[] = [];
  for (let i = 0; i < count; i++) {
    let left = "";
    for (let j = 0; j < 7; j++) left += String(Math.floor(rand() * 10));
    let right = left;
    if (rand() < 0.5) {
      const pos = Math.floor(rand() * left.length);
      const d = (Number(left[pos]) + 1 + Math.floor(rand() * 9)) % 10;
      right = left.slice(0, pos) + d + left.slice(pos + 1);
    }
    out.push({ left, right });
  }
  return out;
}
