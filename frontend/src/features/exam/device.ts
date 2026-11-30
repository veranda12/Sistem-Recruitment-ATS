// Laporan perangkat untuk kebijakan per jadwal (header X-Exam-Device). Server yang memutuskan; nilai ini dapat
// dipalsukan sehingga hanya menyaring perangkat yang jujur, bukan pengaman anti-curang.
// screen.width dipakai (bukan lebar jendela) agar laptop dengan jendela setengah layar tidak ditolak.

export function deviceHeaders(): Record<string, string> {
  try {
    const coarse = window.matchMedia?.("(pointer: coarse)").matches ?? false;
    const touch = Math.min(Math.max(navigator.maxTouchPoints ?? 0, 0), 64);
    return { "X-Exam-Device": `screen=${Math.round(window.screen.width)};pointer=${coarse ? "coarse" : "fine"};touch=${touch}` };
  } catch {
    return {};
  }
}

export const devicePolicyLabel: Record<string, string> = {
  any: "Semua perangkat",
  desktop_only: "Wajib Laptop/PC (layar minimal 1024 px)",
};
