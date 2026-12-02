import { useEffect, useRef, useState } from "react";
import { Alert, Button, cx } from "../../ui";
import type { AutosaveQueue } from "./autosave";
import { fmtRemaining } from "./draftStore";
import { answeredCount, firstOpen, markAt, practicePairs, setMark, testRemaining, type Mark } from "./ketelitian";
import type { ExamItem } from "./transport";

type Props = {
  items: ExamItem[];
  queue: AutosaveQueue;
  startedAt: number | null;
  onStart: (at: number) => void;
  /** Dipanggil sekali saat waktu tes habis atau peserta menekan Selesai. */
  onFinished: () => void;
  submitting: boolean;
  submitErr: string;
  onRetrySubmit: () => void;
  rerender: () => void;
};

type Pair = { left: string; right: string };

/** Ruang tes Ketelitian & Kecepatan: instruksi, latihan 5 pasangan, lalu halaman pasangan berwaktu total. */
export function KetelitianBoard(p: Props) {
  const first = p.items[0]!.ketelitian!;
  const [now, setNow] = useState(Date.now());
  const [page, setPage] = useState(0);
  const [practice, setPractice] = useState<{ pairs: Pair[]; marks: string; checked: boolean } | null>(null);
  const [done, setDone] = useState(false);
  const finished = useRef(false);

  useEffect(() => {
    if (p.startedAt === null) return;
    const t = setInterval(() => setNow(Date.now()), 250);
    return () => clearInterval(t);
  }, [p.startedAt]);

  const left = p.startedAt !== null ? testRemaining(p.startedAt, now, first.seconds) : first.seconds * 1000;
  const timeUp = p.startedAt !== null && left === 0;

  const finish = () => {
    if (finished.current) return;
    finished.current = true;
    setDone(true);
    void p.queue.flush();
    p.onFinished();
  };
  const finishRef = useRef(finish);
  finishRef.current = finish;
  useEffect(() => {
    if (timeUp) finishRef.current();
  }, [timeUp]);

  const item = p.items[page];
  const size = item?.ketelitian?.pairs.length ?? 0;
  const marks = item ? (p.queue.valueOf(item.itemId)?.marks ?? "") : "";
  const totalAnswered = p.items.reduce((n, it) => n + answeredCount(p.queue.valueOf(it.itemId)?.marks ?? ""), 0);

  const mark = (index: number, m: Mark) => {
    if (practice && p.startedAt === null) {
      if (!practice.checked) setPractice({ ...practice, marks: setMark(practice.marks, index, m, practice.pairs.length) });
      return;
    }
    if (!item || done) return;
    const next = setMark(marks, index, m, size);
    p.queue.set(item.itemId, next ? { marks: next } : null);
    p.rerender();
  };
  const go = (i: number) => {
    void p.queue.flush();
    setPage(i);
    document.getElementById("judul-halaman")?.focus();
  };

  // Keyboard (PC): S = SAMA, B = BEDA pada pasangan pertama yang belum dijawab di halaman ini.
  const keyRef = useRef<(m: Mark) => void>(() => undefined);
  keyRef.current = (m: Mark) => {
    if (practice && p.startedAt === null) {
      const i = firstOpen(practice.marks, practice.pairs.length);
      if (i >= 0) mark(i, m);
      return;
    }
    const i = firstOpen(marks, size);
    if (i >= 0) mark(i, m);
  };
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const k = e.key.toLowerCase();
      if (k === "s" || k === "b") {
        e.preventDefault();
        keyRef.current(k === "s" ? "S" : "B");
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  if (done || timeUp) {
    return (
      <div className="mx-auto max-w-xl px-4 py-10 text-center">
        <h1 className="text-[22px]">{timeUp ? "Waktu tes habis" : "Tes selesai"}</h1>
        <p className="mt-2 text-ink-2" role="status">
          {p.submitting ? "Mengirim jawaban..." : "Jawaban sedang dikirim ke server."}
        </p>
        {p.submitErr ? (
          <div className="mt-4 text-left">
            <Alert tone="warning" title="Belum terkirim">
              {p.submitErr}
            </Alert>
            <Button variant="primary" className="mt-3" busy={p.submitting} onClick={p.onRetrySubmit}>
              Kirim lagi
            </Button>
          </div>
        ) : null}
      </div>
    );
  }

  if (p.startedAt === null) {
    if (practice) {
      const correct = practice.pairs.filter((pr, i) => markAt(practice.marks, i) === (pr.left === pr.right ? "S" : "B")).length;
      return (
        <div className="mx-auto max-w-2xl px-4 py-6">
          <h1 className="text-[20px]">Latihan</h1>
          <p className="text-sm text-ink-2">Latihan tidak dinilai dan tidak dikirim ke server.</p>
          <PairList pairs={practice.pairs} marks={practice.marks} offset={0} onMark={mark} reveal={practice.checked} />
          {practice.checked ? (
            <div className="mt-4">
              <Alert tone="info" title="Hasil latihan">
                Benar {correct} dari {practice.pairs.length}.
              </Alert>
              <Button variant="primary" className="mt-3" onClick={() => p.onStart(Date.now())}>
                Mulai tes sekarang
              </Button>
            </div>
          ) : (
            <Button className="mt-4" onClick={() => setPractice({ ...practice, checked: true })}>
              Periksa latihan
            </Button>
          )}
        </div>
      );
    }
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <h1 className="text-[24px]">Tes Ketelitian & Kecepatan</h1>
        <p className="mt-3 whitespace-pre-line">{p.items[0]!.stem}</p>
        <ul className="mt-4 list-disc pl-5 text-[15px]">
          <li>Bandingkan teks kiri dan kanan pada setiap baris. Tekan SAMA bila persis sama, BEDA bila ada satu karakter yang berbeda.</li>
          <li>
            Ada {first.totalPairs} pasangan dalam {first.pages} halaman. Waktu tes {Math.round(first.seconds / 60)} menit, berjalan sejak Anda menekan Mulai tes.
          </li>
          <li>Kerjakan secepat dan seteliti mungkin. Jawaban salah mengurangi nilai, jadi lewati pasangan yang Anda ragukan.</li>
          <li>Di PC, tombol S dan B pada keyboard mengisi pasangan pertama yang belum dijawab.</li>
          <li>Bila koneksi terputus, tetap kerjakan: jawaban dikirim otomatis saat tersambung kembali.</li>
        </ul>
        <div className="mt-6 flex flex-wrap gap-2">
          <Button onClick={() => setPractice({ pairs: practicePairs(5), marks: "", checked: false })}>Coba latihan</Button>
          <Button variant="primary" onClick={() => p.onStart(Date.now())}>
            Mulai tes
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto flex max-w-2xl flex-col px-4 py-4 pb-28">
      <div className="flex items-baseline justify-between gap-2">
        <h1 id="judul-halaman" tabIndex={-1} className="text-[18px]" aria-live="polite">
          Halaman {page + 1} dari {first.pages}
        </h1>
        <p className="text-[15px] font-semibold tabular-nums">
          <span className="sr-only">Sisa waktu tes </span>
          {fmtRemaining(left)}
        </p>
      </div>
      <div className="mt-1 h-2 w-full overflow-hidden rounded-full bg-surface" aria-hidden>
        <div className="h-full bg-primary transition-[width] duration-200" style={{ width: `${(left / (first.seconds * 1000)) * 100}%` }} />
      </div>
      <p className="mt-1 text-[13px] text-ink-2">
        Dijawab {totalAnswered} dari {first.totalPairs}
        {item && !p.queue.isCommitted(item.itemId) ? " · menunggu terkirim" : " · tersimpan di server"}
      </p>
      {item?.ketelitian ? <PairList pairs={item.ketelitian.pairs} marks={marks} offset={page * 10} onMark={mark} /> : null}
      <div className="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-white px-4 py-2 pb-[max(8px,env(safe-area-inset-bottom))]">
        <div className="mx-auto flex max-w-2xl items-center justify-between gap-2">
          <Button disabled={page === 0} onClick={() => go(page - 1)}>
            Sebelumnya
          </Button>
          {page < p.items.length - 1 ? (
            <Button variant="primary" onClick={() => go(page + 1)}>
              Berikutnya
            </Button>
          ) : (
            <Button variant="primary" onClick={finish}>
              Selesai
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}

function PairList({ pairs, marks, offset, onMark, reveal }: { pairs: Pair[]; marks: string; offset: number; onMark: (i: number, m: Mark) => void; reveal?: boolean }) {
  return (
    <ol className="mt-3 flex flex-col gap-2" aria-label="Pasangan">
      {pairs.map((pr, i) => {
        const m = markAt(marks, i);
        const n = offset + i + 1;
        const right = reveal ? (pr.left === pr.right ? "S" : "B") : null;
        return (
          <li key={i} className={cx("rounded-md border px-3 py-2", reveal && m && m !== right ? "border-danger" : "border-line")}>
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
              <span className="w-7 text-sm text-ink-2">{n}.</span>
              <span className="min-w-0 flex-1 font-mono text-[17px] tracking-wide">
                <span>{pr.left}</span>
                <span className="mx-3 text-ink-2" aria-hidden>
                  |
                </span>
                <span>{pr.right}</span>
              </span>
              <span className="flex gap-2" role="group" aria-label={`Pasangan ${n}`}>
                {(["S", "B"] as const).map((k) => (
                  <button
                    key={k}
                    type="button"
                    aria-pressed={m === k}
                    className={cx("h-11 min-w-20 rounded-md border px-3 text-[15px] font-semibold", m === k ? "border-primary bg-primary text-white" : "border-line-strong bg-white")}
                    onClick={() => onMark(i, k)}
                  >
                    {k === "S" ? "SAMA" : "BEDA"}
                  </button>
                ))}
              </span>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
