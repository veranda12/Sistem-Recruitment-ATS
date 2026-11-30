// Logika Kraepelin/Pauli di perangkat peserta. Modul murni (tanpa React) agar bisa diuji dengan jam palsu.
//
// Timer kolom berjalan di perangkat agar tes tetap jalan saat koneksi putus (keputusan Paket 6). Server hanya menerima
// jawaban per kolom lewat autosave biasa, lalu menandai pola waktu yang tidak wajar untuk ditinjau manusia.

export type ColumnClock = { index: number; remainingMs: number; done: boolean };

/** Kolom aktif (indeks 0) pada saat `now`, dari waktu mulai kolom pertama. done = semua kolom sudah lewat. */
export function columnAt(startedAt: number, now: number, secondsPerColumn: number, columns: number): ColumnClock {
  const per = secondsPerColumn * 1000;
  const elapsed = Math.max(0, now - startedAt);
  const index = Math.floor(elapsed / per);
  if (index >= columns) return { index: columns, remainingMs: 0, done: true };
  return { index, remainingMs: per - (elapsed - index * per), done: false };
}

/**
 * Waktu mulai pengganti bila draft lokal hilang (perangkat lain, penyimpanan dibersihkan) tetapi server sudah punya
 * jawaban: peserta lanjut dari kolom sesudah kolom terakhir yang terisi, dengan waktu kolom penuh.
 * Mengembalikan null bila belum ada jawaban (peserta belum mulai).
 */
export function fallbackStart(answers: (string | null | undefined)[], secondsPerColumn: number, now: number): number | null {
  let last = -1;
  answers.forEach((a, i) => {
    if (a) last = i;
  });
  if (last < 0) return null;
  return now - (last + 1) * secondsPerColumn * 1000;
}

/** Tambah satu digit jawaban; diabaikan bila kolom sudah penuh atau bukan digit. */
export function appendDigit(current: string, digit: string, rows: number): string {
  if (!/^[0-9]$/.test(digit) || current.length >= rows) return current;
  return current + digit;
}

export function removeDigit(current: string): string {
  return current.slice(0, -1);
}

/** Jawaban benar satu baris: digit terakhir dari jumlah dua angka berurutan. */
export function rowAnswer(digits: string, row: number): number {
  return (Number(digits[row]) + Number(digits[row + 1])) % 10;
}

/** Kolom latihan acak (tidak dikirim ke server dan tidak dinilai). */
export function practiceDigits(rows: number, rand: () => number = Math.random): string {
  let s = "";
  for (let i = 0; i <= rows; i++) s += String(1 + Math.floor(rand() * 9));
  return s;
}

export function practiceScore(digits: string, answers: string): { correct: number; wrong: number } {
  let correct = 0;
  for (let i = 0; i < answers.length; i++) if (Number(answers[i]) === rowAnswer(digits, i)) correct++;
  return { correct, wrong: answers.length - correct };
}
