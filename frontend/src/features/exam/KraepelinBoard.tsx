import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Alert, Button, cx } from "../../ui";
import type { AutosaveQueue } from "./autosave";
import { appendDigit, columnAt, practiceDigits, practiceScore, removeDigit } from "./kraepelin";
import type { ExamItem } from "./transport";

type Props = {
  items: ExamItem[];
  queue: AutosaveQueue;
  startedAt: number | null;
  onStart: (at: number) => void;
  /** Dipanggil sekali setelah kolom terakhir habis. */
  onFinished: () => void;
  submitting: boolean;
  submitErr: string;
  onRetrySubmit: () => void;
  rerender: () => void;
};

const PRACTICE_ROWS = 10;
const PRACTICE_SECONDS = 30;

/** Ruang tes Kraepelin/Pauli: instruksi, satu kolom latihan, lalu kolom berwaktu yang berpindah otomatis. */
export function KraepelinBoard(p: Props) {
  const first = p.items[0]!.kraepelin!;
  const [now, setNow] = useState(Date.now());
  const [practice, setPractice] = useState<{ digits: string; answers: string; endsAt: number } | null>(null);
  const finished = useRef(false);

  // Interval rapat agar perpindahan kolom tepat waktu; hanya selama kolom latihan atau tes berjalan.
  const ticking = practice !== null || p.startedAt !== null;
  useEffect(() => {
    if (!ticking) return;
    const t = setInterval(() => setNow(Date.now()), 200);
    return () => clearInterval(t);
  }, [ticking]);

  const clock = p.startedAt !== null ? columnAt(p.startedAt, now, first.secondsPerColumn, first.columns) : null;
  const colIndex = clock?.index ?? 0;

  // Pindah kolom: kirim jawaban kolom sebelumnya segera.
  const lastCol = useRef(colIndex);
  useEffect(() => {
    if (lastCol.current !== colIndex) {
      lastCol.current = colIndex;
      void p.queue.flush();
    }
  }, [colIndex, p.queue]);

  useEffect(() => {
    if (clock?.done && !finished.current) {
      finished.current = true;
      p.onFinished();
    }
  }, [clock?.done, p]);

  const practiceLeft = practice ? Math.max(0, practice.endsAt - now) : 0;
  const practiceOver = practice !== null && practiceLeft === 0;

  const item = clock && !clock.done ? p.items[colIndex] : undefined;
  const value = item ? (p.queue.valueOf(item.itemId)?.digits ?? "") : "";

  const press = (key: string) => {
    if (practice && !practiceOver && p.startedAt === null) {
      const next = key === "del" ? removeDigit(practice.answers) : appendDigit(practice.answers, key, PRACTICE_ROWS);
      setPractice({ ...practice, answers: next });
      return;
    }
    if (!item) return;
    const rows = item.kraepelin!.rows;
    const next = key === "del" ? removeDigit(value) : appendDigit(value, key, rows);
    if (next === value) return;
    p.queue.set(item.itemId, next ? { digits: next } : null);
    p.rerender();
  };
  const pressRef = useRef(press);
  pressRef.current = press;

  // Keyboard fisik (PC): angka 0-9 dan Backspace.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      if (/^[0-9]$/.test(e.key)) {
        e.preventDefault();
        pressRef.current(e.key);
      } else if (e.key === "Backspace") {
        e.preventDefault();
        pressRef.current("del");
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  if (clock?.done) {
    return (
      <div className="mx-auto max-w-xl px-4 py-10 text-center">
        <h1 className="text-[22px]">Semua kolom selesai</h1>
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
      const score = practiceScore(practice.digits, practice.answers);
      return (
        <div className="mx-auto flex max-w-xl flex-col px-4 py-6">
          <p className="text-sm text-ink-2">Latihan tidak dinilai dan tidak dikirim ke server.</p>
          {practiceOver ? (
            <div className="mt-4">
              <h1 className="text-[20px]">Latihan selesai</h1>
              <Alert tone="info" title="Latihan selesai">
                Benar {score.correct}, salah {score.wrong} dari {practice.answers.length} jawaban.
              </Alert>
              <div className="mt-4 flex flex-wrap gap-2">
                <Button onClick={() => setPractice({ digits: practiceDigits(PRACTICE_ROWS), answers: "", endsAt: Date.now() + PRACTICE_SECONDS * 1000 })}>Ulangi latihan</Button>
                <Button variant="primary" onClick={() => p.onStart(Date.now())}>
                  Mulai tes sekarang
                </Button>
              </div>
            </div>
          ) : (
            <Column digits={practice.digits} answers={practice.answers} label="Latihan" remainingMs={practiceLeft} totalMs={PRACTICE_SECONDS * 1000} onPress={press} />
          )}
        </div>
      );
    }
    return (
      <div className="mx-auto max-w-2xl px-4 py-8">
        <h1 className="text-[24px]">Tes Kraepelin</h1>
        <p className="mt-3 whitespace-pre-line">{p.items[0]!.stem}</p>
        <ul className="mt-4 list-disc pl-5 text-[15px]">
          <li>Jumlahkan dua angka yang berdekatan dari atas ke bawah, lalu ketik angka terakhir hasilnya. Contoh: 7 dan 8 = 15, ketik 5.</li>
          <li>
            Ada {first.columns} kolom. Setiap kolom {first.secondsPerColumn} detik dan berpindah otomatis, walau belum selesai.
          </li>
          <li>Kerjakan secepat dan seteliti mungkin. Kolom yang sudah lewat tidak dapat dibuka lagi.</li>
          <li>Gunakan tombol angka di layar atau keyboard. Tombol Hapus menghapus angka terakhir di kolom yang sedang berjalan.</li>
          <li>Bila koneksi terputus, tetap kerjakan: jawaban dikirim otomatis saat tersambung kembali.</li>
        </ul>
        <div className="mt-6 flex flex-wrap gap-2">
          <Button onClick={() => setPractice({ digits: practiceDigits(PRACTICE_ROWS), answers: "", endsAt: Date.now() + PRACTICE_SECONDS * 1000 })}>Coba kolom latihan</Button>
          <Button variant="primary" onClick={() => p.onStart(Date.now())}>
            Mulai tes
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto flex max-w-xl flex-col px-4 py-4">
      <Column
        digits={item!.kraepelin!.digits}
        answers={value}
        label={`Kolom ${colIndex + 1} dari ${first.columns}`}
        remainingMs={clock!.remainingMs}
        totalMs={first.secondsPerColumn * 1000}
        onPress={press}
        saved={p.queue.isCommitted(item!.itemId)}
      />
    </div>
  );
}

function Column({ digits, answers, label, remainingMs, totalMs, onPress, saved }: {
  digits: string;
  answers: string;
  label: string;
  remainingMs: number;
  totalMs: number;
  onPress: (key: string) => void;
  saved?: boolean;
}) {
  const current = useRef<HTMLLIElement>(null);
  useLayoutEffect(() => {
    current.current?.scrollIntoView({ block: "center" });
  }, [answers.length, digits]);
  const rows = digits.length - 1;
  // Jam render bisa tertinggal satu tick dari waktu mulai; sisa waktu tidak boleh tampil melebihi waktu kolom.
  const left = Math.min(remainingMs, totalMs);
  return (
    <section aria-labelledby="judul-kolom" className="flex flex-col">
      <div className="flex items-baseline justify-between gap-2">
        <h1 id="judul-kolom" className="text-[18px]" aria-live="polite">
          {label}
        </h1>
        <p className="text-[15px] font-semibold tabular-nums">
          <span className="sr-only">Sisa waktu kolom </span>
          {Math.ceil(left / 1000)} detik
        </p>
      </div>
      <div className="mt-1 h-2 w-full overflow-hidden rounded-full bg-surface" aria-hidden>
        <div className="h-full bg-primary transition-[width] duration-200" style={{ width: `${(left / totalMs) * 100}%` }} />
      </div>
      <p className="mt-1 text-[13px] text-ink-2">
        Baris {Math.min(answers.length + 1, rows)} dari {rows}
        {saved === undefined ? "" : saved ? " · tersimpan di server" : " · menunggu terkirim"}
      </p>
      <ol className="mt-3 h-[38dvh] overflow-y-auto rounded-md border border-line px-4 py-2 font-mono text-[22px] leading-none" aria-label="Kolom angka">
        {digits.split("").map((d, i) => (
          <li key={i} ref={i === answers.length ? current : undefined} className="flex items-center gap-6">
            <span className={cx("w-6 text-center", i === answers.length || i === answers.length + 1 ? "font-bold text-ink" : "text-ink-2")}>{d}</span>
            {i < rows ? (
              <span
                className={cx(
                  "my-1 inline-flex h-8 w-8 items-center justify-center rounded border text-[18px]",
                  i === answers.length ? "border-primary ring-2 ring-primary" : "border-line",
                )}
                aria-label={i < answers.length ? `Jawaban baris ${i + 1}: ${answers[i]}` : i === answers.length ? `Baris ${i + 1}, giliran Anda` : undefined}
              >
                {answers[i] ?? ""}
              </span>
            ) : null}
          </li>
        ))}
      </ol>
      <div className="mt-3 grid grid-cols-3 gap-2" role="group" aria-label="Papan angka">
        {["1", "2", "3", "4", "5", "6", "7", "8", "9"].map((k) => (
          <button key={k} type="button" className="h-14 rounded-md border border-line-strong bg-white text-[22px] font-semibold active:bg-primary-soft" onClick={() => onPress(k)}>
            {k}
          </button>
        ))}
        <button type="button" className="h-14 rounded-md border border-line-strong bg-white text-[16px] font-semibold active:bg-primary-soft" onClick={() => onPress("del")}>
          Hapus
        </button>
        <button type="button" className="h-14 rounded-md border border-line-strong bg-white text-[22px] font-semibold active:bg-primary-soft" onClick={() => onPress("0")}>
          0
        </button>
        <span aria-hidden />
      </div>
    </section>
  );
}
