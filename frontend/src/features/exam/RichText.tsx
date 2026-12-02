import { imageUrl, splitImageTokens } from "./imageTokens";

/** Teks dengan gambar soal. Teks tetap dirender sebagai teks biasa (tanpa HTML); gambar dimuat dari endpoint terlindungi. */
export function RichText({ text, attemptId, label }: { text: string; attemptId?: string; label: string }) {
  let n = 0;
  return (
    <>
      {splitImageTokens(text).map((s, i) =>
        s.kind === "text" ? (
          <span key={i}>{s.text}</span>
        ) : (
          <img
            key={i}
            src={imageUrl(s.id, attemptId)}
            alt={`${label}, gambar ${++n}`}
            loading="eager"
            className="my-2 block h-auto max-h-64 max-w-full rounded border border-line bg-white"
          />
        ),
      )}
    </>
  );
}
