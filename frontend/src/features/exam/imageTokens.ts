// Teks soal/opsi dapat memuat token [gambar:<uuid>] yang merujuk gambar di bank soal (pekerjaan 1-3c).
// Pemecahan token murni (tanpa React) agar dapat diuji; komponennya RichText.tsx.

export type Segment = { kind: "text"; text: string } | { kind: "image"; id: string };

const TOKEN = /\[gambar:([0-9a-fA-F-]{36})\]/g;

export function splitImageTokens(text: string): Segment[] {
  const out: Segment[] = [];
  let last = 0;
  for (const m of text.matchAll(TOKEN)) {
    const at = m.index ?? 0;
    if (at > last) out.push({ kind: "text", text: text.slice(last, at) });
    out.push({ kind: "image", id: m[1]!.toLowerCase() });
    last = at + m[0].length;
  }
  if (last < text.length) out.push({ kind: "text", text: text.slice(last) });
  return out;
}

/** URL gambar: peserta lewat percobaannya sendiri, staf lewat endpoint pratinjau. */
export function imageUrl(id: string, attemptId?: string): string {
  return attemptId ? `/api/v1/exam-attempts/${attemptId}/images/${id}` : `/api/v1/exam-images/${id}`;
}
